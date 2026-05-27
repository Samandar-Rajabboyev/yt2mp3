package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func checkDependency(name string) error {
	_, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("'%s' is not installed. Please install it first", name)
	}
	return nil
}

func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "-",
		"?", "", "\"", "", "<", "", ">", "", "|", "-",
	)
	return strings.TrimSpace(replacer.Replace(name))
}

func getVideoTitle(url string) (string, error) {
	cmd := exec.Command("yt-dlp", "--get-title", "--no-playlist", url)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to fetch video title: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func downloadMP3WithCover(url, outputDir string) error {
	// Step 1: Get title for display
	fmt.Println("🔍 Fetching video info...")
	title, err := getVideoTitle(url)
	if err != nil {
		return err
	}
	fmt.Printf("🎬 Title: %s\n", title)

	safeTitle := sanitizeFilename(title)
	outputTemplate := filepath.Join(outputDir, safeTitle+".%(ext)s")

	// Step 2: Download best audio + embed thumbnail in one yt-dlp call
	fmt.Println("⬇️  Downloading audio and thumbnail...")
	cmd := exec.Command("yt-dlp",
		"--no-playlist",
		"--extract-audio",
		"--audio-format", "mp3",
		"--audio-quality", "0", // best quality
		"--embed-thumbnail",    // embed cover art
		"--add-metadata",       // embed title, artist, etc.
		"--convert-thumbnails", "jpg", // ensure ffmpeg can embed it
		"--output", outputTemplate,
		url,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("download failed: %w", err)
	}

	finalPath := filepath.Join(outputDir, safeTitle+".mp3")
	fmt.Printf("\n✅ Done! Saved to: %s\n", finalPath)
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("YouTube → MP3 Converter (with cover art)")
		fmt.Println("Usage:  yt2mp3 <youtube-url> [output-dir]")
		fmt.Println("Example: yt2mp3 https://www.youtube.com/watch?v=dQw4w9WgXcQ ./music")
		os.Exit(1)
	}

	url := os.Args[1]
	outputDir := "."
	if len(os.Args) >= 3 {
		outputDir = os.Args[2]
	}

	// Validate dependencies
	for _, dep := range []string{"yt-dlp", "ffmpeg"} {
		if err := checkDependency(dep); err != nil {
			fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
			os.Exit(1)
		}
	}

	// Create output directory if needed
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Cannot create output dir: %v\n", err)
		os.Exit(1)
	}

	if err := downloadMP3WithCover(url, outputDir); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
		os.Exit(1)
	}
}
