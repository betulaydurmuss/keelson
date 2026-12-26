// Package project reads a schema and the files of all its environments.
package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/tree"
)

// File is one of the files of an environment.
type File struct {
	Name     string
	Optional bool
	Missing  bool
	Err      error
	Notes    []tree.Note
}

// Over is a value that hides one of an earlier file.
type Over struct {
	Path  string
	Below *tree.Node
	Above *tree.Node
}

// Env is an environment with its files laid over each other.
type Env struct {
	schema.Env
	Root  *tree.Node
	Files []File
	Overs []Over
}

// Snapshot is a project at one moment. It is never changed.
type Snapshot struct {
	Dir    string
	Name   string
	Schema *schema.Schema
	Envs   []*Env
	Read   time.Time
}

// Find looks for a schema in a folder and the folders around it. A schema
// itself can be named, too.
func Find(name string) (string, error) {
	abs, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return abs, nil
	}
	for d := abs; ; d = filepath.Dir(d) {
		for _, f := range schema.Files {
			if info, err := os.Stat(filepath.Join(d, f)); err == nil && info.Mode().IsRegular() {
				return filepath.Join(d, f), nil
			}
		}
		if filepath.Dir(d) == d {
			return "", fmt.Errorf("there is no %s in %s or above it; keelson init writes one", schema.Files[0], name)
		}
	}
}

// Load reads the project a folder belongs to, or that of a schema.
func Load(name string) (*Snapshot, error) {
	file, err := Find(name)
	if err != nil {
		return nil, err
	}
	doc, err := ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(file), err)
	}
	sch, err := schema.Read(doc)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(file), err)
	}
	sch.File = filepath.Base(file)
	return From(filepath.Dir(file), sch), nil
}

// From reads the files a schema names, seen from a folder.
func From(dir string, sch *schema.Schema) *Snapshot {
	s := &Snapshot{Dir: dir, Schema: sch, Read: time.Now().UTC(), Name: filepath.Base(dir)}
	for _, e := range sch.Envs {
		s.Envs = append(s.Envs, s.env(e))
	}
	return s
}

func (s *Snapshot) path(name string) string {
	name = filepath.FromSlash(strings.TrimSuffix(name, "?"))
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(s.Dir, name)
}

// env reads the files of an environment. One that cannot be read does not
// stop the others.
func (s *Snapshot) env(e schema.Env) *Env {
	out := &Env{Env: e, Root: &tree.Node{Kind: tree.Map}}
	for _, name := range e.Files {
		f := File{Name: strings.TrimSuffix(name, "?"), Optional: strings.HasSuffix(name, "?")}
		doc, err := ReadFile(s.path(name))
		switch {
		case missing(err):
			f.Missing = true
		case err != nil:
			var p *os.PathError
			if errors.As(err, &p) {
				err = p.Err
			}
			f.Err = err
		default:
			f.Notes = doc.Notes
			out.add(f.Name, doc.Root)
		}
		out.Files = append(out.Files, f)
	}
	return out
}

func (e *Env) add(name string, root *tree.Node) {
	root.Name(name)
	e.Root = tree.Over(e.Root, root, func(path string, below, above *tree.Node) {
		e.Overs = append(e.Overs, Over{path, below, above})
	})
}

// Env finds an environment by name, nil if there is none.
func (s *Snapshot) Env(name string) *Env {
	for _, e := range s.Envs {
		if e.Name == name {
			return e
		}
	}
	return nil
}

// Try is an environment made of a text that is in no file.
func (s *Snapshot) Try(like, format, text string) *Env {
	out := &Env{Env: schema.Env{Name: like}, Root: &tree.Node{Kind: tree.Map}}
	if e := s.Env(like); e != nil {
		out.Live = e.Live
	}
	f := File{Name: "this text"}
	doc, err := Parse(format, text)
	if f.Err = err; err == nil {
		f.Notes = doc.Notes
		out.add(f.Name, doc.Root)
	}
	out.Files = []File{f}
	return out
}
