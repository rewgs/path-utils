package pathutils

import (
	"io/fs"
	"log"
	"path/filepath"
	"strings"
)

func FindFilesByExtension(rootPath string, extension string) (matches []string) {
	err := filepath.WalkDir(rootPath, func(path string, file fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !file.IsDir() && strings.HasSuffix(file.Name(), extension) {
			matches = append(matches, path)
		}
		return nil
	})

	if err != nil {
		log.Fatalf("error walking the directory: %v", err)
	}

	return
}
