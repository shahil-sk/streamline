package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func truncateRunes(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return string(r[:maxLen])
	}
	return string(r[:maxLen-3]) + "..."
}

func selectPlaylistItems(opts downloadOpts) (string, error) {
	fmt.Println("Fetching playlist items...")

	args := buildBaseYTDLPArgs(opts.proxyURL, opts.cookies, opts.ffmpegPath, 1, false, opts.quiet)
	args = append(args, "--flat-playlist", "--dump-json", opts.url)

	cmd := exec.Command(opts.ytdlpPath, args...)
	cmd.Env = cmdEnvWithFFmpeg(os.Environ(), filepath.Dir(opts.ffmpegPath))

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start yt-dlp: %w", err)
	}

	var items []string
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 1024*1024), 10*1024*1024)

	count := 1
	keys := []string{"title", "fulltitle", "name", "track", "id", "url", "webpage_url"}
	for scanner.Scan() {
		var raw map[string]interface{}
		if err := json.Unmarshal(scanner.Bytes(), &raw); err == nil {
			title := ""
			for _, k := range keys {
				if val, ok := raw[k].(string); ok && val != "" && val != "NA" && val != "null" {
					title = val
					break
				}
			}
			if title == "" {
				title = "Unknown Item"
			}
			items = append(items, fmt.Sprintf("%d. %s", count, truncateRunes(title, 60)))
			count++
		}
	}

	scanErr := scanner.Err()
	waitErr := cmd.Wait()
	if scanErr != nil {
		return "", fmt.Errorf("failed reading playlist output: %w", scanErr)
	}
	if waitErr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return "", fmt.Errorf("failed to fetch playlist: %w\n%s", waitErr, msg)
		}
		return "", fmt.Errorf("failed to fetch playlist: %w", waitErr)
	}

	if len(items) == 0 {
		return "", nil // Not a playlist or no items
	}

	fmt.Println("Select playlist items to download (e.g. 1,3,5-7 or all):")
	for _, item := range items {
		fmt.Println(item)
	}
	fmt.Print("Selection: ")

	sc := bufio.NewScanner(os.Stdin)
	if !sc.Scan() {
		return "", fmt.Errorf("selection cancelled")
	}

	sel := strings.TrimSpace(sc.Text())
	if sel == "" {
		return "", fmt.Errorf("no items selected")
	}
	if strings.EqualFold(sel, "all") {
		return "", nil
	}

	var selectedIndices []string
	for _, p := range strings.Split(sel, ",") {
		if p = strings.TrimSpace(p); p != "" {
			selectedIndices = append(selectedIndices, p)
		}
	}
	return strings.Join(selectedIndices, ","), nil
}
