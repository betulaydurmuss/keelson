package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

// folder writes files in the way "name", "text", ...
func folder(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	for i := 0; i < len(files); i += 2 {
		put(t, dir, files[i], files[i+1])
	}
	return dir
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

const schemaText = "environments:\n  dev: [base.yaml, conf/dev.toml]\n  prod: {files: [base.yaml, 'local.json?', gone.json, bad.json], live: true}\n"

func TestLoad(t *testing.T) {
	dir := folder(t, "keelson.yaml", schemaText, "base.yaml", "a: 1\nb: {c: x, d: y}\n", "conf/dev.toml", "a = 2\n[b]\nd = 'z'\n", "bad.json", "{\n \"a\": 1,\n}")
	s, err := Load(filepath.Join(dir, "conf"))
	if err != nil {
		t.Fatal(err)
	}
	dev, prod := s.Env("dev"), s.Env("prod")
	if s.Dir != dir || dev.Root.Get("a").Text != "2" || dev.Root.Get("b").Get("c").Text != "x" || dev.Root.Get("b").Get("d").File != "conf/dev.toml" || len(dev.Overs) != 2 || dev.Overs[0].Below.File != "base.yaml" {
		t.Errorf("%+v", dev)
	}
	f := prod.Files
	if len(f) != 4 || !f[1].Missing || !f[1].Optional || !f[2].Missing || f[2].Optional || tree.Line(f[3].Err) != 3 || prod.Root.Get("a").Text != "1" || !prod.Live {
		t.Errorf("%+v", f)
	}
	if s.Env("test") != nil {
		t.Error("an environment out of nowhere")
	}
}

func TestLoadRefuses(t *testing.T) {
	for text, want := range map[string]string{"a: [": "keelson.yaml: line 1", "keys: {}": "keelson.yaml: line 1", "- a": "settings are a map"} {
		if _, err := Load(folder(t, "keelson.yaml", text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", text, err)
		}
	}
	if _, err := Load(filepath.Join(t.TempDir(), "gone")); err == nil {
		t.Error("loaded nothing")
	}
}

func TestFormats(t *testing.T) {
	for name, want := range map[string]string{".env": "env", ".env.prod": "env", "x/prod.env": "env", "a.YML": "yaml", "a.toml": "toml", "a.json": "json", "a.ini": "", "env": ""} {
		if got := Format(name); got != want {
			t.Errorf("%s: %q", name, got)
		}
	}
	for format, text := range map[string]string{"env": "A=1", "yaml": "A: 1", "toml": "A = 1", "json": `{"A": 1}`} {
		if d, err := Parse(format, text); err != nil || d.Root.Get("A").Text != "1" {
			t.Errorf("%s: %v", format, err)
		}
		if d, err := Parse(format, ""); format != "json" && (err != nil || d.Root.Kind != tree.Map) {
			t.Errorf("empty %s: %v", format, err)
		}
	}
	if _, err := Parse("", "x"); err == nil {
		t.Error("read a file of no format")
	}
}

func TestTry(t *testing.T) {
	s, err := Load(folder(t, "keelson.yaml", schemaText))
	if err != nil {
		t.Fatal(err)
	}
	if e := s.Try("prod", "env", "A=1"); !e.Live || e.Root.Get("A").File != "this text" {
		t.Errorf("%+v", e)
	}
	if e := s.Try("dev", "json", "{"); e.Files[0].Err == nil {
		t.Error("read half a file")
	}
}

func TestWatch(t *testing.T) {
	dir := folder(t, "keelson.yaml", "environments: {dev: a.env}", "a.env", "A=1")
	l, err := Watch(dir)
	if err != nil {
		t.Fatal(err)
	}
	changes, cancel := l.Subscribe()
	defer cancel()
	told := func() bool {
		l.Refresh()
		select {
		case <-changes:
			return true
		default:
			return false
		}
	}
	if told() {
		t.Error("told about nothing")
	}
	put(t, dir, "a.env", "A=20")
	if !told() {
		t.Error("a change went unnoticed")
	}
	if s, n, _ := l.Now(); s.Env("dev").Root.Get("A").Text != "20" || n != 2 {
		t.Error("the old value")
	}
	put(t, dir, "keelson.yaml", "environments: [")
	if !told() || told() {
		t.Error("a broken schema has to be told once")
	}
	if s, _, msg := l.Now(); s == nil || !strings.Contains(msg, "keelson.yaml") {
		t.Error(msg)
	}
	put(t, dir, "keelson.yaml", "environments: {dev: a.env, prod: a.env}")
	if !told() {
		t.Error("mended without a word")
	}
	if s, _, msg := l.Now(); msg != "" || len(s.Envs) != 2 {
		t.Error(msg)
	}
}
