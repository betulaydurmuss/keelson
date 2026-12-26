package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/betulaydurmuss/keelson/internal/demo"
	"github.com/betulaydurmuss/keelson/internal/infer"
	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/sample"
	"github.com/betulaydurmuss/keelson/internal/schema"
)

func init() {
	register(command{"init", "write a first schema from the files that are there", initCmd})
	register(command{"example", "write an example of a file to copy", exampleCmd})
	register(command{"docs", "write a table of all settings in Markdown", docsCmd})
	register(command{"demo", "write a made-up project to try things on", demoCmd})
}

func initCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("init", stderr, "[name=file,file ...]")
	dir := fs.String("dir", ".", "folder of the project")
	dry := fs.Bool("print", false, "print the schema instead of writing it")
	if err := fs.read(args); err != nil {
		return err
	}
	if !*dry {
		for _, f := range schema.Files {
			if _, err := os.Stat(filepath.Join(*dir, f)); err == nil {
				return fmt.Errorf("%s is there already", f)
			}
		}
	}
	envs, err := infer.Named(fs.args)
	if len(fs.args) == 0 {
		envs, err = infer.Discover(*dir)
	}
	if err != nil {
		return err
	}
	p := project.From(*dir, &schema.Schema{Envs: envs})
	for _, e := range p.Envs {
		for _, f := range e.Files {
			if f.Missing {
				return fmt.Errorf("%s: there is no file %s", e.Name, f.Name)
			}
			if f.Err != nil {
				return fmt.Errorf("%s: %w", f.Name, f.Err)
			}
		}
	}
	text := infer.Schema(p)
	if *dry {
		_, err = io.WriteString(stdout, text)
		return err
	}
	name := filepath.Join(*dir, schema.Files[0])
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // the folder the user named; the schema holds no secrets
	if err != nil {
		return err
	}
	if _, err = f.WriteString(text); err == nil {
		_, err = fmt.Fprintf(stdout, "wrote %s; read it through, then: keelson check\n", name)
	}
	return errors.Join(err, f.Close())
}

func exampleCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("example", stderr)
	env := fs.String("env", "", "leave out what does not belong to this environment")
	as := fs.String("as", "env", "format: env or yaml")
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	if *env != "" {
		if _, err := pick(p, *env); err != nil {
			return err
		}
	}
	var text string
	switch *as {
	case "env":
		var left int
		if text, left = sample.Env(p.Schema, *env); left > 0 {
			fmt.Fprintf(stderr, "keelson example: %d settings are no names for variables and left out; -as yaml has them\n", left)
		}
	case "yaml":
		if text, err = sample.YAML(p.Schema, *env); err != nil {
			return err
		}
	default:
		return errors.New("-as: use env or yaml")
	}
	_, err = io.WriteString(stdout, text)
	return err
}

func docsCmd(args []string, stdout, stderr io.Writer) error {
	p, err := newSource("docs", stderr).open(args)
	if err != nil {
		return err
	}
	_, err = io.WriteString(stdout, sample.Markdown(p.Schema))
	return err
}

func demoCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("demo", stderr, "")
	dir := fs.String("dir", "", "new folder for the project")
	if err := fs.read(args); err != nil {
		return err
	}
	if *dir == "" {
		return errors.New("name a new folder with -dir")
	}
	if err := demo.Write(*dir); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stdout, "wrote a made-up project to %s\ntry: keelson check %s\n", *dir, *dir)
	return err
}
