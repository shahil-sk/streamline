<p align="center">
  <img src="https://github.com/user-attachments/assets/83c7f414-a8ea-4316-8ca3-9314fa6bb857" width="180" alt="Streamline Logo"/>
</p>

<h1 align="center">Streamline</h1>

<p align="center">
  <strong>A lightning-fast, ultra-portable media downloader for 1000+ sites (YouTube, SoundCloud, Instagram, TikTok, X, etc.) with Native SponsorBlock Support.</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Linux_|_macOS_|_Windows-1f1f1f?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Built_with-Go-1f1f1f?style=for-the-badge&logo=go" />
  <img src="https://img.shields.io/badge/License-GPLv3-1f1f1f?style=for-the-badge" />
</p>

<br/>

## Overview

**Streamline** provides an interactive and highly optimized CLI experience for downloading high-quality audio and video. It wraps industry-standard tools into a beautifully simple interface, while adding powerful custom features like **native DNS-over-HTTPS (DoH)** to bypass restrictive corporate/school firewalls.

## Features

- **Multi-Platform Support**: Works flawlessly with **1000+ platforms** including YouTube, SoundCloud, Instagram, TikTok, and X.
- **Audio Extraction**: Converts media to high-quality formats (MP3, FLAC, M4A, WAV, OPUS).
- **Playlist Item Selector**: Pass `--select` to interactively select specific items from a playlist using a TUI checkbox menu.
- **Batch & Concurrent Downloading**: Pass multiple URLs or a `.txt` file (`--batch`) and download them concurrently (`-j 5`).
- **Timestamp Clipping**: Download only a specific section of a video/audio using `--start` and `--end` (e.g. `--start 01:00 --end 02:30`).
- **Rich Metadata**: Automatically embeds ID3 tags, artist metadata, and cover art into the downloaded files.
- **Interactive Prompts**: Clean, intuitive TUI for selecting media quality and formats.
- **SponsorBlock Integration**: Use `--sponsorblock-remove` or `--sponsorblock-mark` followed by categories (e.g., `all`, `sponsor`) to handle baked-in sponsor segments, intros, and outros natively via `yt-dlp`.
- **Subtitle Embedding**: Embed auto-generated or official subtitles directly into video files.
- **Firewall & DNS Bypass**: Use the `--dns` flag with a DoH endpoint (e.g. `https://dns.google/resolve`) to securely route traffic through a custom Go-native proxy, bypassing Network Restricted Modes.
- **Zero Configuration**: Available as a fully bundled single-binary containing all underlying dependencies.

---

## Usage

### Download Audio (with metadata & cover art)

```bash
streamline -m <url>
```

### Download Video (interactive quality selection)

```bash
streamline -v <url>
```

### Playlist Item Selector (TUI)

```bash
streamline -m --select <playlist-url>
```

### Batch & Concurrent Downloads

Download a list of URLs from a file, running 3 downloads at a time:
```bash
streamline -v --batch urls.txt -j 3
```
You can also just pass multiple URLs directly:
```bash
streamline -m <url1> <url2> <url3> -j 3
```

### Timestamp Clipping

Only want a specific part of a long video or podcast?
```bash
streamline -v --start 01:20 --end 03:45 <url>
```

### Bypass Restricted Networks

If your network forces YouTube Restricted Mode, bypass it using DoH:
```bash
streamline -v --dns https://dns.google/resolve <url>
```

### Additional Flags

```bash
  [ Core ]
  -m          Music/audio mode
  -v          Video mode
  -o          Output directory (default: current directory)
  -q          Quiet mode (skip prompts, use best quality)
  --update    Update yt-dlp to latest release
  --about     Author, version, and detected tool info

  [ Media Processing ]
  --container Output video container: mp4, mkv, webm, mov (default: mp4/mkv)
  --subs      Embed subtitles (video only)
  --sub-langs Subtitle languages regex (default: en.*,-live_chat)
  --start     Start timestamp for clipping (e.g. 01:00)
  --end       End timestamp for clipping (e.g. 02:30)

  [ SponsorBlock ]
  --sponsorblock-remove CATS  SponsorBlock categories to remove (e.g. default)
  --sponsorblock-mark CATS    SponsorBlock categories to mark as chapters (e.g. all)

  [ Batch & Playlist ]
  --batch        File containing URLs to download
  -j             Number of concurrent downloads (default: 1)
  -N,--fragments Concurrent DASH/HLS fragments (default: 4)
  --no-playlist  Download single video even if URL references a playlist
  --select       Interactive playlist item selector (single URL)

  [ Network & Auth ]
  --cookies   Browser name (chrome, firefox) or path to cookies.txt
  --dns       Bypass system DNS via custom server or DoH endpoint
```

---

## Installation

### Prebuilt Bundled Binary (Recommended)
Download the latest portable release for your OS from the **[Releases](https://github.com/shahil-sk/streamline/releases)** page. The bundled release contains `yt-dlp` and `ffmpeg` embedded directly inside the binary.

> **Note for YouTube:** Install a JavaScript runtime (recommended: [Deno](https://deno.com/)) on your `PATH` so `yt-dlp` can solve YouTube player challenges for full HD/4K formats. `bun` and `node` are also auto-detected as fallbacks.

```bash
chmod +x streamline-linux-amd64-bundled
sudo mv streamline-linux-amd64-bundled /usr/local/bin/streamline
```

### Build From Source

**Requirements:**
* Go 1.21+
* `make` (optional)
* Optional: `deno` (recommended), `bun`, or `node` for full YouTube format access

#### 1. Lightweight Build
Produces a small (~2 MB) binary. Requires `yt-dlp` and `ffmpeg` to be installed on the target machine.
```bash
git clone https://github.com/shahil-sk/streamline.git
cd streamline
go build -ldflags="-s -w" -trimpath -o streamline ./cmd/streamline
```

#### 2. Bundled Build
Embeds `yt-dlp` and `ffmpeg` placed in `cmd/streamline/` into the executable.
```bash
make build-portable
# Or manually build using the 'bundled' tag:
# go build -tags bundled -ldflags="-s -w" -trimpath -o streamline ./cmd/streamline
```

---

## Contributing
Pull requests are welcome! If you have improvements, performance ideas, or bug fixes, feel free to open an issue or submit a PR.

---

## License

Licensed under the [GNU General Public License v3.0](LICENSE).
