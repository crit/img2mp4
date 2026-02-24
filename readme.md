# img2mp4

A Go CLI tool that takes images and/or directories, natural-sorts them by filename, and renders a hard-cut slideshow MP4 with a fixed duration per image using `ffmpeg`.

## Features

- **Recursive Image Discovery**: Scans directories for `.jpg`, `.jpeg`, `.png`, `.webp`, `.tif`, and `.tiff` files.
- **Natural Sorting**: Intelligently sorts filenames (e.g., `img2.jpg` before `img10.jpg`) and prioritizes files with more leading zeros (e.g., `0002.png < 02.png < 2.png`).
- **FFmpeg Integration**: Uses the `concat` demuxer for efficient video generation.
- **Fit Modes**:
    - `contain`: Scales the image to fit 1080p, adding background padding if necessary.
    - `cover`: Scales and crops the image to fill the 1080p frame.
- **Customizable**: Control duration, background color, and output settings.

## Prerequisites

- [Go](https://golang.org/doc/install) (version 1.25.6 or later)
- [FFmpeg](https://ffmpeg.org/download.html) (must be available in your `PATH`)

## Installation

Clone the repository and build the binary:

```bash
git clone https://github.com/crit/img2mp4.git
cd img2mp4
go build -o img2mp4 ./cmd/img2mp4
```

## Usage

Basic usage:

```bash
./img2mp4 -o output.mp4 -d 2.0 /path/to/images
```

### Flags

| Flag | Alias | Default | Description |
| --- | --- | --- | --- |
| `--output` | `-o` | (required) | Output filename (e.g., `video.mp4`) |
| `--duration` | `-d` | `2.0` | Duration in seconds per image |
| `--fit` | | `contain` | Fit mode: `contain` or `cover` |
| `--bg` | | `black` | Background color for `contain` mode padding |
| `--recursive` | | `true` | Recursively scan directories for images |
| `--dry-run` | | `false` | Print the `ffmpeg` command and exit without rendering |

### Examples

**Create a slideshow with 3 seconds per image, covering the frame:**

```bash
./img2mp4 -o vacation.mp4 -d 3 --fit cover ./photos
```

**Using a custom background color for letterboxing:**

```bash
./img2mp4 -o out.mp4 --bg "white" ./images
```

**Dry run to see the `ffmpeg` command:**

```bash
./img2mp4 -o test.mp4 --dry-run ./testdata
```

## Natural Sort Logic

The tool uses a custom natural sort algorithm:
1. Splits filenames into alternating digit and non-digit runs.
2. Compares corresponding runs.
3. For digit runs:
    - Compares numeric values.
    - If values are equal, the string with **more** leading zeros sorts first (e.g., `0002 < 02 < 2`).
4. For text runs:
    - Compares case-insensitively.

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build ./...
```
