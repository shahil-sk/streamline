package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const (
	defaultSubLangs  = "en.*,-live_chat"
	defaultFragments = 4
)

type downloadOpts struct {
	ytdlpPath     string
	ffmpegPath    string
	workDir       string
	url           string
	outDir        string
	proxyURL      string
	quiet         bool
	sponsorRemove string
	sponsorMark   string
	subtitles     bool
	subLangs      string
	container     string
	noPlaylist    bool
	fragments     int
	start         string
	end           string
	playlistItems string
	cookies       string
}

var jsRuntimeWarnOnce sync.Once

// detectJSRuntime finds a JS runtime supported by yt-dlp for YouTube EJS
// challenge solving. Deno is enabled by default in yt-dlp; bun and node
// require an explicit --js-runtimes flag.
func detectJSRuntime() (string, []string) {
	if _, err := exec.LookPath(exeName("deno")); err == nil {
		return "deno", nil
	}
	if _, err := exec.LookPath(exeName("bun")); err == nil {
		return "bun", []string{"--js-runtimes", "bun"}
	}
	if _, err := exec.LookPath(exeName("node")); err == nil {
		return "node", []string{"--js-runtimes", "node"}
	}
	return "", nil
}

func warnMissingJSRuntime(quiet bool) {
	if quiet {
		return
	}
	jsRuntimeWarnOnce.Do(func() {
		printStatus("warning", "No JS runtime (deno, bun, node) found; YouTube formats may be limited. Install deno for full quality.")
	})
}

func appendCookieArgs(args []string, cookies string) []string {
	if cookies == "" {
		return args
	}
	if strings.Contains(cookies, ".") || strings.Contains(cookies, "/") || strings.Contains(cookies, "\\") {
		return append(args, "--cookies", cookies)
	}
	return append(args, "--cookies-from-browser", cookies)
}

func resolveContainerFormat(container string) (string, error) {
	c := strings.ToLower(strings.TrimSpace(container))
	switch c {
	case "":
		return "mp4/mkv", nil
	case "mp4", "mkv", "webm", "mov":
		return c, nil
	default:
		return "", fmt.Errorf("unsupported container %q (use mp4, mkv, webm, or mov)", container)
	}
}

// cmdEnvWithFFmpeg returns a copy of baseEnv with ffmpegDir prepended to PATH
// without duplicating the PATH entry (case-insensitive for Windows).
func cmdEnvWithFFmpeg(baseEnv []string, ffmpegDir string) []string {
	if ffmpegDir == "" {
		return baseEnv
	}
	sep := string(filepath.ListSeparator)
	out := make([]string, 0, len(baseEnv)+1)
	found := false
	for _, entry := range baseEnv {
		key, val, ok := strings.Cut(entry, "=")
		if ok && strings.EqualFold(key, "PATH") {
			if !found {
				out = append(out, key+"="+ffmpegDir+sep+val)
				found = true
			}
			continue
		}
		out = append(out, entry)
	}
	if !found {
		out = append(out, "PATH="+ffmpegDir)
	}
	return out
}

func buildBaseYTDLPArgs(proxyURL, cookies, ffmpegPath string, fragments int, noPlaylist bool, quiet bool) []string {
	args := []string{
		"--socket-timeout", "30",
		"--retries", "10",
		"--fragment-retries", "10",
		"--file-access-retries", "3",
		"--retry-sleep", "linear=1::2",
		"--continue",
		"--windows-filenames",
		"--trim-filenames", "200",
		"--legacy-server-connect",
	}
	if ffmpegPath != "" {
		args = append(args, "--ffmpeg-location", ffmpegPath)
	}
	if fragments > 1 {
		args = append(args, "--concurrent-fragments", strconv.Itoa(fragments))
	}
	if noPlaylist {
		args = append(args, "--no-playlist")
	}
	if rt, rtArgs := detectJSRuntime(); rt == "" {
		warnMissingJSRuntime(quiet)
	} else if len(rtArgs) > 0 {
		args = append(args, rtArgs...)
	}
	if proxyURL != "" {
		args = append(args, "--proxy", proxyURL)
	}
	return appendCookieArgs(args, cookies)
}

func appendSectionArgs(args []string, start, end string) []string {
	if start == "" && end == "" {
		return args
	}
	if start == "" {
		start = "0"
	}
	if end == "" {
		end = "inf"
	}
	return append(args, "--download-sections", fmt.Sprintf("*%s-%s", start, end), "--force-keyframes-at-cuts")
}

// runYTDLPWithProgress executes yt-dlp and wires its output directly to the console.
// Injecting ffmpeg's directory into PATH ensures post-processing works cleanly.
func runYTDLPWithProgress(ytdlpPath, ffmpegDir string, quiet bool, args ...string) error {
	if !quiet {
		args = append(args, "--newline")
	} else {
		args = append(args, "--quiet", "--no-warnings")
	}

	cmd := exec.Command(ytdlpPath, args...)
	cmd.Env = cmdEnvWithFFmpeg(os.Environ(), ffmpegDir)

	if !quiet {
		cmd.Stdout = os.Stdout
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("yt-dlp failed: %w", err)
	}
	return nil
}

// embedThumbnail crops a downloaded thumbnail (usually 16:9 from YouTube)
// into a 1:1 square (500x500) and embeds it as album cover art.
func embedThumbnail(ffmpegPath, audioFile, thumbFile string) error {
	ext := strings.ToLower(filepath.Ext(audioFile))
	if ext != ".mp3" && ext != ".m4a" && ext != ".flac" {
		return nil
	}

	printStatus("info", "Cropping thumbnail to square (500×500) and embedding...")

	tempFile := audioFile + ".temp"
	var args []string

	switch ext {
	case ".mp3":
		args = []string{
			"-i", audioFile, "-i", thumbFile,
			"-map", "0:0", "-map", "1:0",
			"-c:a", "copy", "-c:v", "mjpeg",
			"-vf", "crop=min(iw\\,ih):min(iw\\,ih),scale=500:500",
			"-q:v", "2", "-id3v2_version", "3",
			"-metadata:s:v", "title=Album cover",
			"-metadata:s:v", "comment=Cover (front)",
			"-y", "-loglevel", "error", "-f", "mp3", tempFile,
		}
	case ".m4a":
		args = []string{
			"-i", audioFile, "-i", thumbFile,
			"-map", "0:a", "-map", "1:v",
			"-c:a", "copy", "-c:v", "mjpeg",
			"-vf", "crop=min(iw\\,ih):min(iw\\,ih),scale=500:500",
			"-q:v", "2", "-disposition:v", "attached_pic",
			"-y", "-loglevel", "error", "-f", "ipod", tempFile,
		}
	case ".flac":
		args = []string{
			"-i", audioFile, "-i", thumbFile,
			"-map", "0:a", "-map", "1:v",
			"-c:a", "copy", "-c:v", "mjpeg",
			"-vf", "crop=min(iw\\,ih):min(iw\\,ih),scale=500:500",
			"-q:v", "2", "-disposition:v", "attached_pic",
			"-metadata:s:v", "title=Album cover",
			"-metadata:s:v", "comment=Cover (front)",
			"-y", "-loglevel", "error", "-f", "flac", tempFile,
		}
	}

	cmd := exec.Command(ffmpegPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("failed to embed thumbnail: %w\n%s", err, string(output))
	}
	if err := os.Rename(tempFile, audioFile); err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("failed to finalize audio file: %w", err)
	}
	return nil
}

func outputDestPath(outDir, filename string) string {
	if outDir != "" {
		return filepath.Join(outDir, filename)
	}
	return filename
}

func audioDownload(opts downloadOpts) error {
	if !opts.quiet {
		printBanner()
	}

	var audioFmt string
	var audioQuality string
	formats := []string{"mp3", "m4a", "flac", "wav", "opus"}

	if opts.quiet {
		audioFmt = "mp3"
		audioQuality = "0"
	} else {
		fmt.Printf("%s┌─ Audio Format ──────────────────────────────┐%s\n", colorYellow, colorReset)
		for i, f := range formats {
			fmt.Printf("%s│%s %s%d.%s %-40s %s│%s\n",
				colorYellow, colorReset,
				colorGreen, i+1, colorReset,
				strings.ToUpper(f),
				colorYellow, colorReset)
		}
		fmt.Printf("%s└─────────────────────────────────────────────┘%s\n\n", colorYellow, colorReset)

		input := readInput(fmt.Sprintf("%sChoose format (1-%d) [default: 1]:%s ", colorCyan, len(formats), colorReset))
		choice, _ := strconv.Atoi(input)
		if choice < 1 || choice > len(formats) {
			choice = 1
		}
		audioFmt = formats[choice-1]
		fmt.Println()

		if audioFmt == "mp3" || audioFmt == "m4a" || audioFmt == "opus" {
			fmt.Printf("%s┌─ Audio Quality ─────────────────────────────┐%s\n", colorYellow, colorReset)
			qualities := []struct{ label, val string }{
				{"Best VBR (q0, Recommended)", "0"},
				{"320kbps (CBR)", "320K"},
				{"256kbps (High)", "256K"},
				{"192kbps (Standard)", "192K"},
				{"128kbps (Low)", "128K"},
			}
			for i, q := range qualities {
				fmt.Printf("%s│%s %s%d.%s %-40s %s│%s\n",
					colorYellow, colorReset,
					colorGreen, i+1, colorReset,
					q.label,
					colorYellow, colorReset)
			}
			fmt.Printf("%s└─────────────────────────────────────────────┘%s\n\n", colorYellow, colorReset)

			qInput := readInput(fmt.Sprintf("%sChoose quality (1-%d) [default: 1]:%s ", colorCyan, len(qualities), colorReset))
			qChoice, _ := strconv.Atoi(qInput)
			if qChoice < 1 || qChoice > len(qualities) {
				qChoice = 1
			}
			audioQuality = qualities[qChoice-1].val
			fmt.Println()
		}
	}

	printStatus("info", "Starting audio download...")
	if !opts.quiet {
		fmt.Println()
	}

	ffmpegDir := filepath.Dir(opts.ffmpegPath)
	args := buildBaseYTDLPArgs(opts.proxyURL, opts.cookies, opts.ffmpegPath, opts.fragments, opts.noPlaylist, opts.quiet)
	args = append(args,
		"-f", "bestaudio/best",
		"--extract-audio",
		"--audio-format", audioFmt,
		"--write-thumbnail",
		"--convert-thumbnails", "jpg",
		"--embed-metadata",
		"--embed-chapters",
		"-o", filepath.Join(opts.workDir, "%(title)s.%(ext)s"),
	)
	if audioQuality != "" {
		args = append(args, "--audio-quality", audioQuality)
	}
	if opts.sponsorRemove != "" {
		args = append(args, "--sponsorblock-remove", opts.sponsorRemove)
	} else if opts.sponsorMark != "" {
		args = append(args, "--sponsorblock-mark", opts.sponsorMark)
	}
	args = appendSectionArgs(args, opts.start, opts.end)
	if opts.playlistItems != "" {
		args = append(args, "--playlist-items", opts.playlistItems)
	}
	args = append(args, opts.url)

	if err := runYTDLPWithProgress(opts.ytdlpPath, ffmpegDir, opts.quiet, args...); err != nil {
		return err
	}

	audioFiles, err := filepath.Glob(filepath.Join(opts.workDir, "*."+audioFmt))
	if err != nil {
		return fmt.Errorf("failed to scan output directory: %w", err)
	}
	if len(audioFiles) == 0 {
		return fmt.Errorf("no audio file found")
	}

	for _, audioFile := range audioFiles {
		baseWithoutExt := strings.TrimSuffix(audioFile, "."+audioFmt)
		for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
			thumbFile := baseWithoutExt + ext
			if _, err := os.Stat(thumbFile); err == nil {
				if err := embedThumbnail(opts.ffmpegPath, audioFile, thumbFile); err != nil {
					return err
				}
				os.Remove(thumbFile)
				break
			}
		}

		destName := filepath.Base(audioFile)
		if err := moveFile(audioFile, outputDestPath(opts.outDir, destName)); err != nil {
			return fmt.Errorf("failed to save audio file: %w", err)
		}

		if !opts.quiet {
			fmt.Println()
		}
		printStatus("success", fmt.Sprintf("Successfully downloaded: %s%s%s", colorBold, destName, colorReset))
	}
	return nil
}

func isTempArtifact(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".part", ".ytdl", ".temp", ".vtt", ".srt", ".ass", ".lrc":
		return true
	}
	return false
}

func videoDownload(opts downloadOpts) error {
	mergeFmt, err := resolveContainerFormat(opts.container)
	if err != nil {
		return err
	}

	if !opts.quiet {
		printBanner()
	}

	var format string
	presets := []struct{ label, format string }{
		{"Best Quality (Auto)", "bestvideo+bestaudio/best"},
		{"1080p", "bestvideo[height<=1080]+bestaudio/best[height<=1080]"},
		{"720p", "bestvideo[height<=720]+bestaudio/best[height<=720]"},
		{"480p", "bestvideo[height<=480]+bestaudio/best[height<=480]"},
		{"360p", "bestvideo[height<=360]+bestaudio/best[height<=360]"},
		{"Custom Format (Advanced)", ""},
	}

	ffmpegDir := filepath.Dir(opts.ffmpegPath)

	if opts.quiet {
		format = presets[0].format
	} else {
		fmt.Printf("%s┌─ Quality Presets ───────────────────────────┐%s\n", colorYellow, colorReset)
		for i, p := range presets {
			fmt.Printf("%s│%s %s%d.%s %-40s %s│%s\n",
				colorYellow, colorReset,
				colorGreen, i+1, colorReset,
				p.label,
				colorYellow, colorReset)
		}
		fmt.Printf("%s└─────────────────────────────────────────────┘%s\n\n", colorYellow, colorReset)

		input := readInput(fmt.Sprintf("%sChoose quality (1-6) [default: 1]:%s ", colorCyan, colorReset))
		choice := 1
		if input != "" {
			if parsed, err := strconv.Atoi(input); err == nil {
				choice = parsed
			} else {
				choice = 0
			}
		}
		fmt.Println()

		switch {
		case choice > 0 && choice < len(presets):
			format = presets[choice-1].format
		case choice == len(presets):
			fmt.Println("Fetching available formats...")
			listArgs := buildBaseYTDLPArgs(opts.proxyURL, opts.cookies, opts.ffmpegPath, 1, opts.noPlaylist, opts.quiet)
			listArgs = append(listArgs, "-F", opts.url)
			cmd := exec.Command(opts.ytdlpPath, listArgs...)
			cmd.Env = cmdEnvWithFFmpeg(os.Environ(), ffmpegDir)
			output, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("failed to fetch formats: %w\n%s", err, string(output))
			}
			fmt.Println(string(output))
			format = readInput(fmt.Sprintf("\n%sEnter format ID or combination (e.g., 137+140):%s ", colorCyan, colorReset))
			fmt.Println()
			if format == "" {
				printStatus("warning", "No format entered, using best quality")
				format = presets[0].format
			}
		default:
			printStatus("warning", "Invalid choice, using best quality")
			format = presets[0].format
		}
	}

	printStatus("info", "Starting video download...")
	if !opts.quiet {
		fmt.Println()
	}

	args := buildBaseYTDLPArgs(opts.proxyURL, opts.cookies, opts.ffmpegPath, opts.fragments, opts.noPlaylist, opts.quiet)
	args = append(args,
		"-f", format,
		"--merge-output-format", mergeFmt,
		"--embed-metadata",
		"--embed-chapters",
		"-o", filepath.Join(opts.workDir, "%(title)s.%(ext)s"),
	)
	if opts.sponsorRemove != "" {
		args = append(args, "--sponsorblock-remove", opts.sponsorRemove, "--force-keyframes-at-cuts")
	} else if opts.sponsorMark != "" {
		args = append(args, "--sponsorblock-mark", opts.sponsorMark)
	}
	if opts.subtitles {
		subLangs := opts.subLangs
		if subLangs == "" {
			subLangs = defaultSubLangs
		}
		args = append(args,
			"--write-auto-subs", "--write-subs", "--embed-subs",
			"--sub-langs", subLangs,
			"--convert-subs", "srt",
			"--sleep-subtitles", "1",
		)
	}
	args = appendSectionArgs(args, opts.start, opts.end)
	if opts.playlistItems != "" {
		args = append(args, "--playlist-items", opts.playlistItems)
	}
	args = append(args, opts.url)

	if err := runYTDLPWithProgress(opts.ytdlpPath, ffmpegDir, opts.quiet, args...); err != nil {
		return err
	}

	files, err := filepath.Glob(filepath.Join(opts.workDir, "*"))
	if err != nil {
		return fmt.Errorf("failed to scan output directory: %w", err)
	}

	var downloadedCount int
	for _, file := range files {
		if isTempArtifact(file) {
			continue
		}
		fi, err := os.Stat(file)
		if err != nil || fi.IsDir() {
			continue
		}

		destName := filepath.Base(file)
		if err := moveFile(file, outputDestPath(opts.outDir, destName)); err != nil {
			return fmt.Errorf("failed to save video file: %w", err)
		}
		if !opts.quiet {
			fmt.Println()
		}
		printStatus("success", fmt.Sprintf("Successfully downloaded: %s%s%s", colorBold, destName, colorReset))
		downloadedCount++
	}

	if downloadedCount == 0 {
		return fmt.Errorf("no video files downloaded")
	}
	return nil
}
