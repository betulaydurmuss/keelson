// Package demo writes a made-up project: the settings of a harbour in
// three environments, with the mistakes that creep in over the years.
package demo

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed all:harbour
var files embed.FS

// Write puts the project into a folder that is empty or not there yet.
func Write(dir string) error {
	es, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(es) > 0 {
		return errors.New(dir + " is not empty")
	}
	return fs.WalkDir(files, "harbour", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("harbour", filepath.FromSlash(p))
		if err != nil {
			return err
		}
		to := filepath.Join(dir, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0o750)
		}
		b, err := files.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(to, b, 0o600)
	})
}
