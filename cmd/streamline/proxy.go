package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type proxyHandler struct {
	resolver   *net.Resolver
	dohURL     string
	dohClient  *http.Client
	httpClient *http.Client
}

func buildDoHQueryURL(dohURL, host, qtype string) string {
	sep := "?"
	if strings.Contains(dohURL, "?") {
		sep = "&"
	}
	return dohURL + sep + "name=" + url.QueryEscape(host) + "&type=" + url.QueryEscape(qtype)
}

func normalizeDNSAddr(dnsServer string) string {
	if _, _, err := net.SplitHostPort(dnsServer); err == nil {
		return dnsServer
	}
	return net.JoinHostPort(dnsServer, "53")
}

func (p *proxyHandler) lookupDoH(ctx context.Context, host, qtype string) ([]net.IP, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, buildDoHQueryURL(p.dohURL, host, qtype), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/dns-json")
	resp, err := p.dohClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("DoH HTTP %d", resp.StatusCode)
	}

	var res struct {
		Answer []struct {
			Data string `json:"data"`
			Type int    `json:"type"`
		} `json:"Answer"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}

	var ips []net.IP
	for _, a := range res.Answer {
		if a.Type == 1 || a.Type == 28 {
			if ip := net.ParseIP(a.Data); ip != nil {
				ips = append(ips, ip)
			}
		}
	}
	return ips, nil
}

func (p *proxyHandler) lookupIP(ctx context.Context, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}, nil
	}
	if p.dohURL != "" {
		ips, err := p.lookupDoH(ctx, host, "A")
		if err != nil {
			return nil, err
		}
		if len(ips) > 0 {
			return ips, nil
		}
		ips, err = p.lookupDoH(ctx, host, "AAAA")
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, fmt.Errorf("no IPs found via DoH for %s", host)
		}
		return ips, nil
	}
	return p.resolver.LookupIP(ctx, "ip", host)
}

func (p *proxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		host, port, err := net.SplitHostPort(r.Host)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		ips, err := p.lookupIP(ctx, host)
		if err != nil || len(ips) == 0 {
			http.Error(w, "DNS lookup failed", http.StatusBadGateway)
			return
		}

		var destConn net.Conn
		for _, ip := range ips {
			targetAddr := net.JoinHostPort(ip.String(), port)
			destConn, err = net.DialTimeout("tcp", targetAddr, 5*time.Second)
			if err == nil {
				break
			}
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		hijacker, ok := w.(http.Hijacker)
		if !ok {
			destConn.Close()
			http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
			return
		}

		clientConn, bufrw, err := hijacker.Hijack()
		if err != nil {
			destConn.Close()
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		if _, err := clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
			destConn.Close()
			clientConn.Close()
			return
		}
		bufrw.Flush()

		if tcpConn, ok := destConn.(*net.TCPConn); ok {
			tcpConn.SetNoDelay(true)
		}

		go func() {
			defer destConn.Close()
			// Fragment the initial TLS ClientHello to bypass SNI filtering (DPI)
			buf := make([]byte, 4096)
			n, err := bufrw.Read(buf)
			if n > 0 {
				if n > 1 {
					if _, werr := destConn.Write(buf[:1]); werr != nil {
						return
					}
					time.Sleep(5 * time.Millisecond)
					if _, werr := destConn.Write(buf[1:n]); werr != nil {
						return
					}
				} else if _, werr := destConn.Write(buf[:n]); werr != nil {
					return
				}
			}
			if err == nil {
				io.Copy(destConn, bufrw)
			}
		}()
		go func() {
			defer clientConn.Close()
			io.Copy(clientConn, destConn)
		}()
		return
	}

	// Handle plain HTTP using pooled client
	r.RequestURI = ""
	resp, err := p.httpClient.Do(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func startDNSProxy(dnsServer string) (string, func(), error) {
	handler := &proxyHandler{
		dohClient: &http.Client{Timeout: 10 * time.Second},
	}

	if strings.HasPrefix(dnsServer, "https://") {
		handler.dohURL = dnsServer
	} else {
		addr := normalizeDNSAddr(dnsServer)
		handler.resolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{Timeout: 5 * time.Second}
				return d.DialContext(ctx, "udp", addr)
			},
		}
	}

	handler.httpClient = &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:    32,
			IdleConnTimeout: 30 * time.Second,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				host, port, err := net.SplitHostPort(addr)
				if err != nil {
					return nil, err
				}
				ips, err := handler.lookupIP(ctx, host)
				if err != nil || len(ips) == 0 {
					return nil, fmt.Errorf("DNS lookup failed for %s: %w", host, err)
				}
				for _, ip := range ips {
					destConn, dialErr := net.DialTimeout("tcp", net.JoinHostPort(ip.String(), port), 5*time.Second)
					if dialErr == nil {
						return destConn, nil
					}
					err = dialErr
				}
				return nil, err
			},
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}

	srv := &http.Server{Handler: handler}
	go srv.Serve(l)

	return "http://" + l.Addr().String(), func() { srv.Close() }, nil
}
