package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func runYTDLPWithProgress(ytdlpPath, ffmpegDir, description string, quiet bool, args ...string) {
	if !quiet {
		args = append(args, "--newline")
	} else {
		args = append(args, "--quiet", "--no-warnings")
	}

	cmd := exec.Command(ytdlpPath, args...)
	cmd.Env = append(os.Environ(),
		"PATH="+ffmpegDir+string(filepath.ListSeparator)+os.Getenv("PATH"))

	if !quiet {
		cmd.Stdout = os.Stdout
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "\n%s✗ Download failed:%s %v\n", colorRed, colorReset, err)
		os.Exit(1)
	}
}

// embedThumbnail crops the thumbnail to a square, scales it to 500x500,
// and embeds it into the audio file as cover art.
func embedThumbnail(ffmpegPath, audioFile, thumbFile string) {
	ext := strings.ToLower(filepath.Ext(audioFile))
	if ext != ".mp3" && ext != ".m4a" && ext != ".flac" {
		return
	}

	printStatus("info", "Cropping thumbnail to square and embedding...")
	fmt.Println("Embedding album art (500×500)...")

	tempFile := audioFile + ".temp"
	var args []string

	if ext == ".mp3" {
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
	} else if ext == ".m4a" {
		args = []string{
			"-i", audioFile, "-i", thumbFile,
			"-map", "0:a", "-map", "1:v",
			"-c:a", "copy", "-c:v", "mjpeg",
			"-vf", "crop=min(iw\\,ih):min(iw\\,ih),scale=500:500",
			"-q:v", "2", "-disposition:v", "attached_pic",
			"-y", "-loglevel", "error", "-f", "ipod", tempFile,
		}
	} else if ext == ".flac" {
		args = []string{
			"-i", audioFile, "-i", thumbFile,
			"-map", "0:a", "-map", "1:v",
			"-c:a", "copy", "-c:v", "mjpeg",
			"-vf", "crop=min(iw\\,ih):min(iw\\,ih),scale=500:500",
			"-q:v", "2", "-disposition:v", "attached_pic",
			"-y", "-loglevel", "error", "-f", "flac", tempFile,
		}
	}

	cmd := exec.Command(ffmpegPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		exitWithError(fmt.Sprintf("Failed to embed thumbnail: %v\n%s", err, string(output)))
	}
	check(os.Rename(tempFile, audioFile))
}

func audioDownload(ytdlpPath, ffmpegPath, workDir, url, outDir, proxyURL string, quiet bool, sponsorRemove, sponsorMark, start, end, playlistItems, cookies string) {
	if !quiet {
		printBanner()
	}

	var audioFmt string
	var audioQuality string
	formats := []string{"mp3", "m4a", "flac", "wav", "opus"}

	if quiet {
		audioFmt = "mp3"
		audioQuality = "320K"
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
				{"320kbps (Best)", "320K"},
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

	if !quiet {
		fmt.Println("Fetching video information...")
		time.Sleep(500 * time.Millisecond)
	}

	printStatus("info", "Starting audio download...")
	if !quiet {
		fmt.Println()
	}

	ffmpegDir := filepath.Dir(ffmpegPath)

	args := []string{
		"-f", "bestaudio",
		"--extract-audio",
		"--audio-format", audioFmt,
		"--convert-thumbnails", "jpg",
		"--embed-metadata",
		"--embed-chapters",
		"--add-metadata",
		"-o", filepath.Join(workDir, "%(title)s.%(ext)s"),
		"--write-thumbnail",
		"--ffmpeg-location", ffmpegPath,
	}
	if audioQuality != "" {
		args = append(args, "--audio-quality", audioQuality)
	}
	if sponsorRemove != "" {
		args = append(args, "--sponsorblock-remove", sponsorRemove)
		args = append(args, "--force-keyframes-at-cuts")
	} else if sponsorMark != "" {
		args = append(args, "--sponsorblock-mark", sponsorMark)
	}
	if proxyURL != "" {
		args = append(args, "--proxy", proxyURL)
	}
	if cookies != "" {
		if strings.Contains(cookies, ".") || strings.Contains(cookies, "/") || strings.Contains(cookies, "\\") {
			args = append(args, "--cookies", cookies)
		} else {
			args = append(args, "--cookies-from-browser", cookies)
		}
	}
	if start != "" || end != "" {
		if start == "" {
			start = "0"
		}
		if end == "" {
			end = "inf"
		}
		args = append(args, "--download-sections", fmt.Sprintf("*%s-%s", start, end))

		args = append(args, "--force-keyframes-at-cuts")
	}
	if playlistItems != "" {
		args = append(args, "--playlist-items", playlistItems)
	}
	args = append(args, url)

	runYTDLPWithProgress(ytdlpPath, ffmpegDir, "Downloading audio", quiet, args...)

	audioFiles, err := filepath.Glob(filepath.Join(workDir, "*."+audioFmt))
	if err != nil {
		exitWithError(fmt.Sprintf("Failed to scan output directory: %v", err))
	}
	if len(audioFiles) == 0 {
		exitWithError("No audio file found")
	}

	for _, audioFile := range audioFiles {
		baseWithoutExt := strings.TrimSuffix(audioFile, "."+audioFmt)

		thumbExtensions := []string{".jpg", ".jpeg", ".png", ".webp"}
		var thumbFile string
		for _, ext := range thumbExtensions {
			p := baseWithoutExt + ext
			if _, err := os.Stat(p); err == nil {
				thumbFile = p
				break
			}
		}
		if thumbFile != "" {
			embedThumbnail(ffmpegPath, audioFile, thumbFile)
			os.Remove(thumbFile)
		}

		destName := filepath.Base(audioFile)
		destPath := destName
		if outDir != "" {
			destPath = filepath.Join(outDir, destName)
		}
		if err := moveFile(audioFile, destPath); err != nil {
			exitWithError(fmt.Sprintf("Failed to save audio file: %v", err))
		}

		if !quiet {
			fmt.Println()
		}
		printStatus("success", fmt.Sprintf("Successfully downloaded: %s%s%s", colorBold, destName, colorReset))
	}
}

func videoDownload(ytdlpPath, ffmpegPath, workDir, url, outDir, proxyURL string, quiet bool, sponsorRemove, sponsorMark string, subtitles bool, start, end, playlistItems, cookies string) {
	if !quiet {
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

	ffmpegDir := filepath.Dir(ffmpegPath)

	if quiet {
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

		input := readInput(fmt.Sprintf("%sChoose quality (1-6):%s ", colorCyan, colorReset))
		var choice int
		if input != "" {
			choice, _ = strconv.Atoi(input)
		}
		fmt.Println()

		switch {
		case choice > 0 && choice < len(presets):
			format = presets[choice-1].format
		case choice == len(presets):
			fmt.Println("Fetching available formats...")
			args := []string{"--legacy-server-connect", "-F", url}
			if proxyURL != "" {
				args = append([]string{"--proxy", proxyURL}, args...)
			}
			cmd := exec.Command(ytdlpPath, args...)
			cmd.Env = append(os.Environ(),
				"PATH="+ffmpegDir+string(filepath.ListSeparator)+os.Getenv("PATH"))
			output, err := cmd.CombinedOutput()
			if err != nil {
				exitWithError(fmt.Sprintf("Failed to fetch formats:\n%s", string(output)))
			}
			fmt.Println(string(output))
			format = readInput(fmt.Sprintf("\n%sEnter format ID or combination (e.g., 137+140):%s ", colorCyan, colorReset))
			fmt.Println()
			if format == "" {
				printStatus("warning", "No format entered, using best quality")
				format = "bestvideo+bestaudio/best"
			}
		default:
			printStatus("warning", "Invalid choice, using best quality")
			format = "bestvideo+bestaudio/best"
		}
	}

	printStatus("info", "Starting video download...")
	if !quiet {
		fmt.Println()
	}

	args := []string{
		"-f", format,
		"-o", filepath.Join(workDir, "%(title)s.%(ext)s"),
		"--ffmpeg-location", ffmpegPath,
	}
	if sponsorRemove != "" {
		args = append(args, "--sponsorblock-remove", sponsorRemove)
		args = append(args, "--force-keyframes-at-cuts")
	} else if sponsorMark != "" {
		args = append(args, "--sponsorblock-mark", sponsorMark)
	}
	if subtitles {
		args = append(args, "--write-auto-subs", "--write-subs", "--embed-subs", "--sub-langs", "all,-live_chat")
	}
	if proxyURL != "" {
		args = append(args, "--proxy", proxyURL)
	}
	if cookies != "" {
		if strings.Contains(cookies, ".") || strings.Contains(cookies, "/") || strings.Contains(cookies, "\\") {
			args = append(args, "--cookies", cookies)
		} else {
			args = append(args, "--cookies-from-browser", cookies)
		}
	}
	if start != "" || end != "" {
		if start == "" {
			start = "0"
		}
		if end == "" {
			end = "inf"
		}
		args = append(args, "--download-sections", fmt.Sprintf("*%s-%s", start, end))
		args = append(args, "--force-keyframes-at-cuts")
	}
	if playlistItems != "" {
		args = append(args, "--playlist-items", playlistItems)
	}
	args = append(args, url)

	runYTDLPWithProgress(ytdlpPath, ffmpegDir, "Downloading video", quiet, args...)

	files, err := filepath.Glob(filepath.Join(workDir, "*"))
	if err != nil {
		exitWithError(fmt.Sprintf("Failed to scan output directory: %v", err))
	}

	var downloadedCount int
	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file))
		if ext == ".part" || ext == ".ytdl" {
			continue
		}
		fi, err := os.Stat(file)
		if err != nil || fi.IsDir() {
			continue
		}

		destName := filepath.Base(file)
		destPath := destName
		if outDir != "" {
			destPath = filepath.Join(outDir, destName)
		}
		if err := moveFile(file, destPath); err != nil {
			exitWithError(fmt.Sprintf("Failed to save video file: %v", err))
		}
		if !quiet {
			fmt.Println()
		}
		printStatus("success", fmt.Sprintf("Successfully downloaded: %s%s%s", colorBold, destName, colorReset))
		downloadedCount++
	}

	if downloadedCount == 0 {
		exitWithError("No video files downloaded")
	}
}
