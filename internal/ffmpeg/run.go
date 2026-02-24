package ffmpeg

import (
	"os"
	"os/exec"
)

// Run executes ffmpeg with the provided arguments and streams its output to the console.
func Run(args []string) error {
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
