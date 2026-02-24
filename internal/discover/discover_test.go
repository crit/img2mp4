package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscover(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "img2mp4-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Create test structure:
	//   a.jpg
	//   b.png
	//   sub/
	//     c.webp
	//     d.gif
	//   e.tiff

	files := []string{
		"a.jpg",
		"b.png",
		filepath.Join("sub", "c.webp"),
		filepath.Join("sub", "d.gif"),
		"e.tiff",
	}

	for _, f := range files {
		p := filepath.Join(tempDir, f)
		err := os.MkdirAll(filepath.Dir(p), 0755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(p, []byte("test"), 0644)
		if err != nil {
			t.Fatal(err)
		}
	}

	allowlist := []string{".jpg", ".jpeg", ".png", ".webp", ".tif", ".tiff"}

	t.Run("recursive", func(t *testing.T) {
		images, err := Discover([]string{tempDir}, true, allowlist)
		if err != nil {
			t.Fatal(err)
		}
		expected := 4 // a, b, c, e (d is .gif and excluded)
		if len(images) != expected {
			t.Errorf("expected %d images, got %d: %v", expected, len(images), images)
		}
	})

	t.Run("non-recursive", func(t *testing.T) {
		images, err := Discover([]string{tempDir}, false, allowlist)
		if err != nil {
			t.Fatal(err)
		}
		expected := 3 // a, b, e
		if len(images) != expected {
			t.Errorf("expected %d images, got %d: %v", expected, len(images), images)
		}
	})
}
