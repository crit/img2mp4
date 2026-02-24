package concat

import (
	"fmt"
	"os"
	"strings"
)

// WriteConcatList writes the ffmpeg concat-demuxer list to a temporary file.
// Returns the path to the temporary file and a cleanup function.
func WriteConcatList(images []string, duration float64) (string, func(), error) {
	if len(images) == 0 {
		return "", nil, fmt.Errorf("no images provided")
	}

	f, err := os.CreateTemp("", "img2mp4-concat-*.txt")
	if err != nil {
		return "", nil, err
	}
	defer f.Close()

	cleanup := func() {
		os.Remove(f.Name())
	}

	for _, img := range images {
		// Escape single quotes for POSIX ffmpeg concat demuxer
		escaped := strings.ReplaceAll(img, "'", "'\\''")
		fmt.Fprintf(f, "file '%s'\n", escaped)
		fmt.Fprintf(f, "duration %f\n", duration)
	}

	// Repeat last file line to ensure the last image's duration is respected
	lastImg := images[len(images)-1]
	escapedLast := strings.ReplaceAll(lastImg, "'", "'\\''")
	fmt.Fprintf(f, "file '%s'\n", escapedLast)

	return f.Name(), cleanup, nil
}
