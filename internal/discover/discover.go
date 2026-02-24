package discover

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/crit/img2mp4/internal/natsort"
)

// Discover collects image paths from the given input paths.
func Discover(paths []string, recursive bool, allowlist []string) ([]string, error) {
	var images []string
	seen := make(map[string]bool)

	extMap := make(map[string]bool)
	for _, ext := range allowlist {
		extMap[strings.ToLower(ext)] = true
	}

	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}

		fi, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}

		if fi.IsDir() {
			if recursive {
				err = filepath.WalkDir(abs, func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					if !d.IsDir() && isAllowed(path, extMap) {
						if !seen[path] {
							images = append(images, path)
							seen[path] = true
						}
					}
					return nil
				})
				if err != nil {
					return nil, err
				}
			} else {
				entries, err := os.ReadDir(abs)
				if err != nil {
					return nil, err
				}
				for _, entry := range entries {
					if !entry.IsDir() {
						fullPath := filepath.Join(abs, entry.Name())
						if isAllowed(fullPath, extMap) {
							if !seen[fullPath] {
								images = append(images, fullPath)
								seen[fullPath] = true
							}
						}
					}
				}
			}
		} else {
			if isAllowed(abs, extMap) {
				if !seen[abs] {
					images = append(images, abs)
					seen[abs] = true
				}
			}
		}
	}

	// Natural sort by base filename; tie-break by full path
	sort.Slice(images, func(i, j int) bool {
		baseI := filepath.Base(images[i])
		baseJ := filepath.Base(images[j])

		if baseI != baseJ {
			return natsort.Less(baseI, baseJ)
		}
		return strings.ToLower(images[i]) < strings.ToLower(images[j])
	})

	return images, nil
}

func isAllowed(path string, extMap map[string]bool) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return extMap[ext]
}
