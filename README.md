# yt2mp3 — YouTube to MP3 with Cover Art

A small Go CLI tool that downloads any YouTube video as an **MP3** with its **thumbnail embedded as cover art**.

## Requirements

Install these two tools before running:

### macOS
```bash
brew install yt-dlp ffmpeg
```

### Ubuntu / Debian
```bash
sudo apt install ffmpeg
sudo curl -L https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp
sudo chmod +x /usr/local/bin/yt-dlp
```

### Windows
```powershell
winget install yt-dlp ffmpeg
```

## Build & Run

```bash
# Build
go build -o yt2mp3 .

# Run — saves to current directory
./yt2mp3 https://www.youtube.com/watch?v=dQw4w9WgXcQ

# Run — saves to a specific folder
./yt2mp3 https://www.youtube.com/watch?v=dQw4w9WgXcQ ./music
```

## What it does

1. Fetches the video title via `yt-dlp`
2. Downloads the best available audio stream
3. Converts to MP3 at maximum quality (VBR ~320 kbps)
4. Downloads the YouTube thumbnail
5. Embeds the thumbnail as cover art using `ffmpeg`
6. Embeds metadata (title, uploader, etc.) into the ID3 tags
7. Saves the final `.mp3` to the output directory

## Output

```
🔍 Fetching video info...
🎬 Title: Rick Astley - Never Gonna Give You Up
⬇️  Downloading audio and thumbnail...
...
✅ Done! Saved to: ./music/Rick Astley - Never Gonna Give You Up.mp3
```

The resulting MP3 will show cover art in any music player (Spotify, Apple Music, VLC, etc.).

## Notes

- Playlist URLs are intentionally ignored (`--no-playlist`). Pass individual video URLs.
- Special characters in titles are automatically sanitized for safe filenames.
- No third-party Go dependencies — only the standard library.
