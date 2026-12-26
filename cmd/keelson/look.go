package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/drift"
	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/report"
)

func init() {
	register(command{"check", "check the files of all environments", checkCmd})
	register(command{"drift", "lay the environments side by side", driftCmd})
	register(command{"show", "list the settings of an environment", showCmd})
	register(command{"rules", "list what is looked for", rulesCmd})
}

// source are the flags of commands that read a project.
type source struct{ *flags }

func newSource(name string, stderr io.Writer) source {
	return source{newFlags(name, stderr, "[folder or schema]")}
}

func (s source) dir() string {
	if len(s.args) > 0 {
		return s.args[0]
	}
	return "."
}

func (s source) open(args []string) (*project.Snapshot, error) {
	if err := s.read(args); err != nil {
		return nil, err
	}
	if len(s.args) > 1 {
		return nil, errors.New("name one folder")
	}
	return project.Load(s.dir())
}

func formatFlag(fs *flags) *string {
	format := report.Table
	fs.Func("format", "how to write it: table (default), markdown or json", func(s string) error {
		if !slices.Contains([]string{report.Table, report.Markdown, report.JSON}, s) {
			return errors.New("use table, markdown or json")
		}
		format = s
		return nil
	})
	return &format
}

func envFlag(fs *flags) *string { return fs.String("env", "", "the environment, by its name") }

func pick(p *project.Snapshot, name string) (*project.Env, error) {
	if e := p.Env(name); e != nil {
		return e, nil
	}
	var names []string
	for _, e := range p.Envs {
		names = append(names, e.Name)
	}
	return nil, fmt.Errorf("-env: there is no environment %q; there are %s", name, strings.Join(names, ", "))
}

func checkCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("check", stderr)
	format, env := formatFlag(fs.flags), envFlag(fs.flags)
	strict := fs.Bool("strict", false, "exit 1 for warnings, too")
	quiet := fs.Bool("quiet", false, "leave out notes")
	stdin := fs.String("stdin", "", "check standard input as a file of -env in this format: env, yaml, toml or json")
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	var found []check.Finding
	switch {
	case *env == "" && *stdin != "":
		return errors.New("-stdin needs -env")
	case *env == "":
		found = check.Run(p)
	default:
		e, err := pick(p, *env)
		if err != nil {
			return err
		}
		if *stdin != "" {
			if e, err = piped(p, *env, *stdin); err != nil {
				return err
			}
		}
		found = check.One(p.Schema, e)
	}
	if *quiet {
		found = slices.DeleteFunc(found, func(f check.Finding) bool { return f.Level == check.Info })
	}
	if err := report.Findings(stdout, *format, found); err != nil {
		return err
	}
	if worst := check.Worst(found); worst == check.Bad || *strict && worst == check.Warn {
		return errFailed
	}
	return nil
}

const maxInput = 4 << 20

// piped reads an environment from standard input.
func piped(p *project.Snapshot, env, format string) (*project.Env, error) {
	if !slices.Contains([]string{"env", "yaml", "toml", "json"}, format) {
		return nil, errors.New("-stdin: use env, yaml, toml or json")
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, maxInput+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxInput {
		return nil, errors.New("-stdin: the text is larger than 4 MiB")
	}
	return p.Try(env, format, string(b)), nil
}

func driftCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("drift", stderr)
	format := formatFlag(fs.flags)
	all := fs.Bool("all", false, "list settings that are the same everywhere, too")
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	rows := drift.Build(p, check.Run(p))
	if !*all {
		rows = slices.DeleteFunc(rows, func(r drift.Row) bool { return r.State == drift.Same })
	}
	var names []string
	for _, e := range p.Envs {
		names = append(names, e.Name)
	}
	return report.Drift(stdout, *format, names, rows)
}

func showCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("show", stderr)
	format, env := formatFlag(fs.flags), envFlag(fs.flags)
	reveal := fs.Bool("reveal", false, "write secrets, too")
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	e, err := pick(p, *env)
	if err != nil {
		return err
	}
	for _, f := range e.Files {
		if f.Err != nil {
			fmt.Fprintf(stderr, "keelson show: %s is left out: %v\n", f.Name, f.Err)
		}
	}
	return report.Env(stdout, *format, report.Values(p.Schema, e, *reveal))
}

func rulesCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("rules", stderr, "")
	format := formatFlag(fs)
	if err := fs.read(args); err != nil {
		return err
	}
	return report.Codes(stdout, *format)
}
