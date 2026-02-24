package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/crit/img2mp4/internal/concat"
	"github.com/crit/img2mp4/internal/discover"
	"github.com/crit/img2mp4/internal/ffmpeg"
	"github.com/crit/img2mp4/internal/video"
)

type config struct {
	Output    string  `flag:"output" default:""`
	Duration  float64 `flag:"duration" default:"2.0"`
	Fit       string  `flag:"fit" default:"contain"`
	Bg        string  `flag:"bg" default:"black"`
	Recursive bool    `flag:"recursive" default:"true"`
	DryRun    bool    `flag:"dry-run" default:"false"`
}

func main() {
	var cfg config
	flag.StringVar(&cfg.Output, "output", "", "Output filename")
	flag.StringVar(&cfg.Output, "o", "", "Output filename (alias)")
	flag.Float64Var(&cfg.Duration, "duration", 2.0, "Duration per image")
	flag.Float64Var(&cfg.Duration, "d", 2.0, "Duration per image (alias)")
	flag.StringVar(&cfg.Fit, "fit", "contain", "Fit mode: contain|cover")
	flag.StringVar(&cfg.Bg, "bg", "black", "Background color (for contain)")
	flag.BoolVar(&cfg.Recursive, "recursive", true, "Recursive directory scan")
	flag.BoolVar(&cfg.DryRun, "dry-run", false, "Dry run (print ffmpeg command)")

	flag.Parse()
	paths := flag.Args()

	if cfg.Output == "" || len(paths) == 0 {
		fmt.Println("Usage: img2mp4 -o out.mp4 -d 2.0 [paths...]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	allowlist := []string{".jpg", ".jpeg", ".png", ".webp", ".tif", ".tiff"}
	images, err := discover.Discover(paths, cfg.Recursive, allowlist)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error discovering images: %v\n", err)
		os.Exit(1)
	}

	if len(images) == 0 {
		fmt.Fprintf(os.Stderr, "No images found in paths: %v\n", paths)
		os.Exit(1)
	}

	if cfg.Duration <= 0 {
		fmt.Fprintf(os.Stderr, "Duration must be > 0, got %f\n", cfg.Duration)
		os.Exit(1)
	}

	listFile, cleanup, err := concat.WriteConcatList(images, cfg.Duration)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing concat list: %v\n", err)
		os.Exit(1)
	}
	defer cleanup()

	vf, err := video.GenerateVFString(cfg.Fit, cfg.Bg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating video filters: %v\n", err)
		os.Exit(1)
	}

	ffmpegArgs := []string{
		"-y",
		"-f", "concat",
		"-safe", "0",
		"-i", listFile,
		"-vf", vf,
		"-r", "30",
		"-c:v", "libx264",
		"-preset", "medium",
		"-crf", "18",
		"-movflags", "+faststart",
		cfg.Output,
	}

	if cfg.DryRun {
		fmt.Printf("ffmpeg %s\n", strings.Join(ffmpegArgs, " "))
		return
	}

	if err := ffmpeg.Run(ffmpegArgs); err != nil {
		fmt.Fprintf(os.Stderr, "ffmpeg error: %v\n", err)
		os.Exit(1)
	}
}
