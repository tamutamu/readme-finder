package crawler

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"readme-finder-go/internal/config"
)

func FindReadmeFiles(root string, cfg config.App) ([]string, error) {
	var readmes []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || slices.Contains(cfg.SkipDirNames, name)) {
				return filepath.SkipDir
			}
			return nil
		}

		if strings.EqualFold(name, "README.md") {
			readmes = append(readmes, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return readmes, nil
}
