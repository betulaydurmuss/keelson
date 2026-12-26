package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/demo"
	"github.com/betulaydurmuss/keelson/internal/drift"
	"github.com/betulaydurmuss/keelson/internal/project"
)

type view struct {
	write func(w *strings.Builder, format string) error
	want  []string
}

func try(t *testing.T, views map[string]view) {
	t.Helper()
	for name, v := range views {
		for _, f := range []string{Table, Markdown, JSON} {
			var b strings.Builder
			if err := v.write(&b, f); err != nil {
				t.Errorf("%s: %v", name, err)
			}
			if f == JSON {
				if !json.Valid([]byte(b.String())) {
					t.Errorf("%s: %s", name, b.String())
				}
				continue
			}
			for _, w := range v.want {
				if !strings.Contains(b.String(), w) {
					t.Errorf("%s as %s: no %q in\n%s", name, f, w, b.String())
				}
			}
		}
	}
}

func harbour(t *testing.T) *project.Snapshot {
	t.Helper()
	dir := t.TempDir()
	if err := demo.Write(dir); err != nil {
		t.Fatal(err)
	}
	s, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFindings(t *testing.T) {
	fs := check.Run(harbour(t))
	try(t, map[string]view{
		"findings": {func(w *strings.Builder, f string) error { return Findings(w, f, fs) }, []string{"6 bad", "config/prod.toml:10", "at most 40"}},
		"none":     {func(w *strings.Builder, f string) error { return Findings(w, f, nil) }, []string{"0 findings: 0 bad, 0 warnings, 0 notes"}},
		"codes":    {func(w *strings.Builder, f string) error { return Codes(w, f) }, []string{"yaml-trap", "Put it in quotes"}},
	})
}

func TestDriftAndValues(t *testing.T) {
	s := harbour(t)
	rows := drift.Build(s, nil)
	try(t, map[string]view{
		"drift":  {func(w *strings.Builder, f string) error { return Drift(w, f, []string{"dev", "staging", "prod"}, rows) }, []string{"(hidden) B", "64MiB (default)", "128MiB"}},
		"values": {func(w *strings.Builder, f string) error { return Env(w, f, Values(s.Schema, s.Env("prod"), false)) }, []string{"config/prod.toml:10", "(hidden)", "postgres://harbour:(hidden)@db"}},
		"reveal": {func(w *strings.Builder, f string) error { return Env(w, f, Values(s.Schema, s.Env("prod"), true)) }, []string{"nine-anchors"}},
	})
	if got := short(strings.Repeat("é", 50)); len([]rune(got)) != 40 {
		t.Error(got)
	}
}
