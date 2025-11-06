package vault

import (
	"io/fs"
	"path/filepath"
	"strings"
)

type Note struct {
	Path string
	Name string
}

func LoadVault(dir string) ([]Note, error) {
	var notes []Note
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		name := strings.TrimSuffix(d.Name(), ".md")
		notes = append(notes, Note{Path: path, Name: name})
		return nil
	})
	return notes, err
}
