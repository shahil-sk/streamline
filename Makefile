.PHONY: build build-portable test vet clean

# Lightweight build – uses system yt-dlp and ffmpeg (tiny binary, ~2 MB)
# -ldflags="-s -w" strips symbol table + DWARF debug info
# -trimpath removes local file paths embedded in the binary
build:
	go build -ldflags="-s -w" -trimpath -o streamline ./cmd/streamline

# Portable/bundled build – embeds yt-dlp and ffmpeg into the binary
# Place yt-dlp and ffmpeg executables in cmd/streamline/ before running:
#   curl -fsSL https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp_linux -o cmd/streamline/yt-dlp
#   # Extract ffmpeg from https://github.com/yt-dlp/FFmpeg-Builds/releases/latest into cmd/streamline/ffmpeg
#   chmod +x cmd/streamline/yt-dlp cmd/streamline/ffmpeg
build-portable:
	@test -f cmd/streamline/yt-dlp || (echo "Missing cmd/streamline/yt-dlp" && exit 1)
	@test -f cmd/streamline/ffmpeg || (echo "Missing cmd/streamline/ffmpeg" && exit 1)
	go build -tags bundled -ldflags="-s -w" -trimpath -o streamline ./cmd/streamline

test:
	go test -short -v ./...

vet:
	go vet ./...

clean:
	rm -f streamline
