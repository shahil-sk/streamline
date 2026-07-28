package main

import (
	"fmt"
	"runtime"
)

// ANSI colour codes – zeroed out on non-TTY or Windows
var (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

func init() {
	if runtime.GOOS == "windows" || !isTerminal() {
		colorReset, colorRed, colorGreen, colorYellow = "", "", "", ""
		colorBlue, colorCyan, colorBold, colorDim = "", "", "", ""
	}
}

func formatDuration(seconds float64) string {
	if seconds < 0 || seconds > 86400 {
		return "--:--"
	}
	minutes := int(seconds) / 60
	secs := int(seconds) % 60
	if minutes > 60 {
		hours := minutes / 60
		minutes %= 60
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%02d:%02d", minutes, secs)
}

func printBanner() {
	const banner = `   _____ __                               ___          
  / ___// /_________  ____ _____ ___     / (_)___  ___ 
  \__ \/ __/ ___/ _ \/ __ '/ __ '__ \   / / / __ \/ _ \
 ___/ / /_/ /  /  __/ /_/ / / / / / /  / / / / / /  __/
/____/\__/_/   \___/\__,_/_/ /_/ /_/  /_/_/_/ /_/\___/ 
      Universal Media Downloader (1000+ Sites)`
	fmt.Printf("%s%s%s\n\n", colorCyan, banner, colorReset)
}

func printStatus(status, message string) {
	type entry struct{ icon, color string }
	table := map[string]entry{
		"info":    {"[INFO]", colorBlue},
		"success": {"[OK]", colorGreen},
		"warning": {"[WARN]", colorYellow},
		"error":   {"[FAIL]", colorRed},
	}
	e, ok := table[status]
	if !ok {
		e = entry{"[*]", colorReset}
	}
	fmt.Printf("%s%s%s %s\n", e.color, e.icon, colorReset, message)
}
