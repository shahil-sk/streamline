package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
)

const authorTag = "Streamline by SK (Shahil Ahmed)"
const version = "v5.1.0"
const releasesURL = "https://github.com/shahil-sk/streamline/releases/latest"

func usage() {
	fmt.Printf(`%s   _____ __                               ___          
  / ___// /_________  ____ _____ ___     / (_)___  ___ 
  \__ \/ __/ ___/ _ \/ __ '/ __ '__ \   / / / __ \/ _ \
 ___/ / /_/ /  /  __/ /_/ / / / / / /  / / / / / /  __/
/____/\__/_/   \___/\__,_/_/ /_/ /_/  /_/_/_/ /_/\___/ %s
      %sUniversal Media Downloader (1000+ Sites)%s

%sUsage:%s
  streamline [mode] [flags] <url>

%sExamples:%s
  streamline -m https://youtube.com/watch?v=xxxxx
  streamline -v -q -o ~/Downloads https://youtu.be/xxxxx
  streamline -v --container mp4 -N 8 https://youtu.be/xxxxx
  streamline --batch urls.txt -j 4

%sModes:%s
  %s-m%s          Audio only (mp3, m4a, flac, wav, opus)
  %s-v%s          Video + Audio (mp4, mkv, webm, mov)

%sGlobal Flags:%s
  %s-o%s <dir>    Output directory (default: ./)
  %s-q%s          Quiet mode (skip prompts, pick best)
  %s--update%s    Update yt-dlp to latest release
  %s--about%s     Show Author, Version & Tool info

%sMedia Options:%s
  %s--container%s <fmt>    Output container: mp4, mkv, webm, mov (default: mp4/mkv)
  %s--subs%s               Embed subtitles (video only)
  %s--sub-langs%s <langs>  Subtitle languages (default: en.*,-live_chat)
  %s--start%s     <time>   Start timestamp (e.g. 01:00)
  %s--end%s       <time>   End timestamp (e.g. 02:30)

%sSponsorBlock:%s
  %s--sponsorblock-remove%s <cats>  Remove segments (e.g. sponsor,intro)
  %s--sponsorblock-mark%s   <cats>  Mark as chapters

%sBatch & Playlist:%s
  %s--batch%s <file>   Download URLs from file
  %s-j%s      <num>    Concurrent downloads (default: 1)
  %s-N, --fragments%s  Concurrent DASH/HLS fragments (default: 4)
  %s--no-playlist%s    Download single video even if URL has a playlist
  %s--select%s         Interactive playlist selector (single URL)

%sNetwork:%s
  %s--cookies%s <browser|file>  Browser name (chrome, firefox) or cookies.txt path
  %s--dns%s     <server>        Custom DNS / DoH endpoint

`,
		colorCyan, colorReset, colorYellow, colorReset,
		colorGreen, colorReset,
		colorYellow, colorReset,
		// Modes
		colorYellow, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		// Global
		colorYellow, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		// Media
		colorYellow, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		// Sponsorblock
		colorYellow, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		// Batch
		colorYellow, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset,
		// Network
		colorYellow, colorReset,
		colorGreen, colorReset,
		colorGreen, colorReset)
	os.Exit(0)
}

func main() {
	musicMode := flag.Bool("m", false, "Music/audio mode")
	videoMode := flag.Bool("v", false, "Video mode")
	outDir := flag.String("o", "", "Output directory")
	quiet := flag.Bool("q", false, "Quiet mode")
	sponsorRemove := flag.String("sponsorblock-remove", "", "SponsorBlock categories to remove (e.g. default, all)")
	sponsorMark := flag.String("sponsorblock-mark", "", "SponsorBlock categories to mark as chapters (e.g. all)")
	subtitles := flag.Bool("subs", false, "Embed subtitles")
	subLangs := flag.String("sub-langs", defaultSubLangs, "Subtitle languages regex for --subs")
	container := flag.String("container", "", "Output video container (mp4, mkv, webm, mov)")
	noPlaylist := flag.Bool("no-playlist", false, "Download only the single video if URL references a playlist")
	selectItems := flag.Bool("select", false, "Interactive playlist item selector")
	var cookies string
	flag.StringVar(&cookies, "cookies", "", "Browser name (chrome, firefox) or path to cookies.txt")
	flag.StringVar(&cookies, "cookie", "", "Alias for --cookies")
	about := flag.Bool("about", false, "Show author and tool info")
	update := flag.Bool("update", false, "Update yt-dlp to latest release")
	dnsServer := flag.String("dns", "", "Use custom DNS server or DoH endpoint")
	start := flag.String("start", "", "Start timestamp for clipping (e.g. 01:00)")
	end := flag.String("end", "", "End timestamp for clipping (e.g. 02:30)")
	batchFile := flag.String("batch", "", "File containing multiple URLs to download")
	concurrent := flag.Int("j", 1, "Number of concurrent downloads (batch mode)")
	var fragments int
	flag.IntVar(&fragments, "fragments", defaultFragments, "Number of concurrent DASH/HLS fragments")
	flag.IntVar(&fragments, "N", defaultFragments, "Alias for --fragments")

	flag.Usage = usage
	flag.Parse()

	if *about {
		printBanner()
		fmt.Printf("%sStreamline%s is an open-source universal media downloader.\n", colorCyan, colorReset)
		fmt.Printf("Built with love by %sShahil Ahmed (SK)%s\n\n", colorYellow, colorReset)
		fmt.Printf("%sVersion:%s    %s\n", colorCyan, colorReset, version)
		fmt.Printf("%syt-dlp:%s     %s\n", colorCyan, colorReset, toolVersion(exeName("yt-dlp"), "--version"))
		fmt.Printf("%sffmpeg:%s     %s\n", colorCyan, colorReset, toolVersion(exeName("ffmpeg"), "-version"))
		if rt, _ := detectJSRuntime(); rt != "" {
			fmt.Printf("%sJS runtime:%s %s (%s)\n", colorCyan, colorReset, rt, toolVersion(exeName(rt), "--version"))
		} else {
			fmt.Printf("%sJS runtime:%s none (install deno for full YouTube quality)\n", colorCyan, colorReset)
		}
		fmt.Printf("%sGitHub:%s     https://github.com/shahil-sk/streamline\n", colorCyan, colorReset)
		fmt.Printf("%sLicense:%s    GNU GPL v3.0\n\n", colorCyan, colorReset)
		os.Exit(0)
	}

	if *update {
		if isBundled {
			printStatus("info", fmt.Sprintf("Bundled build embeds yt-dlp; download the latest release at %s", releasesURL))
			os.Exit(0)
		}
		ytdlpPath, err := exec.LookPath(exeName("yt-dlp"))
		if err != nil {
			missingDepError("yt-dlp", "https://github.com/yt-dlp/yt-dlp")
		}
		printStatus("info", "Updating yt-dlp...")
		cmd := exec.Command(ytdlpPath, "-U")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			exitWithError(fmt.Sprintf("Failed to update yt-dlp: %v", err))
		}
		os.Exit(0)
	}

	if _, err := resolveContainerFormat(*container); err != nil {
		exitWithError(err.Error())
	}

	var urls []string
	if *batchFile != "" {
		b, err := os.ReadFile(*batchFile)
		if err != nil {
			exitWithError(fmt.Sprintf("Failed to read batch file: %v", err))
		}
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				urls = append(urls, line)
			}
		}
	} else if flag.NArg() > 0 {
		urls = flag.Args()
	}

	// We need at least one URL and a mode (-m or -v)
	if (!*musicMode && !*videoMode) || len(urls) == 0 {
		usage()
	}

	for i, u := range urls {
		u = strings.TrimSpace(u)
		u = strings.Trim(u, `"'`)
		urls[i] = u
		if err := validateURL(u); err != nil {
			exitWithError(fmt.Sprintf("Invalid URL %s: %v", u, err))
		}
	}

	if *outDir != "" {
		if err := os.MkdirAll(*outDir, 0755); err != nil {
			exitWithError(fmt.Sprintf("Failed to create output directory: %v", err))
		}
	}

	if *concurrent < 1 {
		*concurrent = 1
	}
	if fragments < 1 {
		fragments = 1
	}

	exitCode := runDownloads(urls, *musicMode, *outDir, *quiet, *sponsorRemove, *sponsorMark, *subtitles, *subLangs, *container, *noPlaylist, *selectItems, cookies, *dnsServer, *start, *end, *concurrent, fragments)
	os.Exit(exitCode)
}

func runDownloads(urls []string, musicMode bool, outDir string, quiet bool, sponsorRemove, sponsorMark string, subtitles bool, subLangs, container string, noPlaylist, selectItems bool, cookies, dnsServer, start, end string, concurrent, fragments int) int {
	ytdlpPath, ffmpegPath, cleanup := resolveBinaries()
	defer cleanup()

	baseWorkDir, err := os.MkdirTemp("", "streamline-work")
	if err != nil {
		printStatus("error", fmt.Sprintf("Failed to create temp directory: %v", err))
		return 1
	}
	defer os.RemoveAll(baseWorkDir)

	var proxyURL string
	if dnsServer != "" {
		var stopProxy func()
		proxyURL, stopProxy, err = startDNSProxy(dnsServer)
		if err != nil {
			printStatus("error", fmt.Sprintf("Failed to start DNS proxy: %v", err))
			return 1
		}
		defer stopProxy()
	}

	var failed atomic.Int32
	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrent)

	for i, u := range urls {
		wg.Add(1)
		go func(index int, rawURL string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if len(urls) > 1 {
				fmt.Printf("\n%s[%d/%d] Processing: %s%s\n", colorCyan, index+1, len(urls), rawURL, colorReset)
			}

			workDir, err := os.MkdirTemp(baseWorkDir, "job-*")
			if err != nil {
				printStatus("error", fmt.Sprintf("Failed to create job dir for %s: %v", rawURL, err))
				failed.Add(1)
				return
			}
			defer os.RemoveAll(workDir)

			opts := downloadOpts{
				ytdlpPath:     ytdlpPath,
				ffmpegPath:    ffmpegPath,
				workDir:       workDir,
				url:           rawURL,
				outDir:        outDir,
				proxyURL:      proxyURL,
				quiet:         quiet || len(urls) > 1,
				sponsorRemove: sponsorRemove,
				sponsorMark:   sponsorMark,
				subtitles:     subtitles,
				subLangs:      subLangs,
				container:     container,
				noPlaylist:    noPlaylist,
				fragments:     fragments,
				start:         start,
				end:           end,
				cookies:       cookies,
			}

			if selectItems && !opts.quiet {
				plItems, err := selectPlaylistItems(opts)
				if err != nil {
					printStatus("error", err.Error())
					failed.Add(1)
					return
				}
				opts.playlistItems = plItems
			}

			if musicMode {
				err = audioDownload(opts)
			} else {
				err = videoDownload(opts)
			}
			if err != nil {
				printStatus("error", fmt.Sprintf("Download failed (%s): %v", rawURL, err))
				failed.Add(1)
				return
			}
			if len(urls) > 1 {
				fmt.Printf("%s[%d/%d] Completed: %s%s\n", colorGreen, index+1, len(urls), rawURL, colorReset)
			}
		}(i, u)
	}

	wg.Wait()

	if n := failed.Load(); n > 0 {
		if len(urls) > 1 {
			printStatus("warning", fmt.Sprintf("Finished with %d failed download(s) out of %d", n, len(urls)))
		}
		return 1
	}
	return 0
}
