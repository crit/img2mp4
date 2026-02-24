package video

import (
	"fmt"
	"strings"
)

// GenerateVFString returns the -vf string for ffmpeg based on the fit mode and background color.
func GenerateVFString(fit string, bg string) (string, error) {
	width := 1920
	height := 1080

	var vf string
	switch strings.ToLower(fit) {
	case "contain":
		vf = fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=%s",
			width, height, width, height, bg)
	case "cover":
		vf = fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d",
			width, height, width, height)
	default:
		return "", fmt.Errorf("unsupported fit mode: %s", fit)
	}

	return vf + ",format=yuv420p", nil
}
