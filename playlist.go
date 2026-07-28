package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// PlaylistItem fields are dynamic depending on the platform.

func selectPlaylistItems(ytdlpPath, url, proxyURL, cookies string) string {
	fmt.Println("Fetching playlist items...")

	args := []string{"--legacy-server-connect", "--flat-playlist", "--dump-json", url}
	if proxyURL != "" {
		args = append([]string{"--proxy", proxyURL}, args...)
	}
	if cookies != "" {
		if strings.Contains(cookies, ".") || strings.Contains(cookies, "/") || strings.Contains(cookies, "\\") {
			args = append([]string{"--cookies", cookies}, args...)
		} else {
			args = append([]string{"--cookies-from-browser", cookies}, args...)
		}
	}

	cmd := exec.Command(ytdlpPath, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		exitWithError("Failed to create stdout pipe")
	}

	if err := cmd.Start(); err != nil {
		exitWithError("Failed to start yt-dlp")
	}

	var items []string
	var indices []string

	scanner := bufio.NewScanner(stdout)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	count := 1
	for scanner.Scan() {
		line := scanner.Text()
		var raw map[string]interface{}
		if err := json.Unmarshal([]byte(line), &raw); err == nil {
			title := ""

			// Try to find the best descriptive string in the JSON object
			keys := []string{"title", "fulltitle", "name", "track", "id", "url", "webpage_url"}
			for _, k := range keys {
				if val, ok := raw[k].(string); ok && val != "" && val != "NA" && val != "null" {
					title = val
					break
				}
			}

			if title == "" {
				title = "Unknown Item"
			}
			if len(title) > 60 {
				title = title[:57] + "..."
			}
			items = append(items, fmt.Sprintf("%d. %s", count, title))
			indices = append(indices, strconv.Itoa(count))
			count++
		}
	}

	cmd.Wait()

	if len(items) == 0 {
		return "" // Not a playlist or no items
	}

	fmt.Println("Select playlist items to download (comma separated, e.g. 1,3,4):")
	for _, item := range items {
		fmt.Println(item)
	}
	fmt.Print("Selection: ")

	sc := bufio.NewScanner(os.Stdin)
	if !sc.Scan() {
		exitWithError("Selection cancelled")
	}

	sel := strings.TrimSpace(sc.Text())
	if sel == "" {
		exitWithError("No items selected")
	}

	parts := strings.Split(sel, ",")
	var selectedIndices []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			selectedIndices = append(selectedIndices, p)
		}
	}

	return strings.Join(selectedIndices, ",")
}
