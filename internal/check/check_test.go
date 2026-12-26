package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/project"
)

// load writes a schema and the files dev.yaml, live.yaml and more.
func load(t *testing.T, keys, dev, live string, more ...string) *project.Snapshot {
	t.Helper()
	dir := t.TempDir()
	files := append([]string{"dev.yaml", dev, "live.yaml", live}, more...)
	head := "environments: {dev: [dev.yaml, 'x.yaml?', 'x.env?'], live: {files: [live.yaml], live: true}}\n"
	files = append(files, "keelson.yaml", head+keys)
	for i := 0; i < len(files); i += 2 {
		if files[i+1] == "-" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, files[i]), []byte(files[i+1]), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func codes(fs []Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Code)
	}
	return strings.Join(out, " ")
}

// Every code is raised by one of these, and nothing else is.
func TestCodes(t *testing.T) {
	seen := map[string]bool{}
	for _, x := range []struct{ code, where, text, keys, dev, live, name, more string }{
		{"unreadable", "live.yaml:2", "tabs", "", "", "a:\n\tb: 1", "", ""},
		{"no-file", "live.yaml:0", "there is no file live.yaml", "", "", "-", "", ""},
		{"missing", "live.yaml:0", "not set", "keys: {a: {required: true}}", "a: x", "", "", ""},
		{"empty", "live.yaml:1", "empty", "keys: {a: {required: true}}", "a: x", "a: ''", "", ""},
		{"wrong-type", "live.yaml:2", "x: it is not a whole number", "keys: {a: int}", "a: 1", "\na: x", "", ""},
		{"not-allowed", "dev.yaml:1", "one of b, c", "keys: {a: {values: [b, c]}}", "a: d", "a: b", "", ""},
		{"out-of-range", "dev.yaml:1", "at most 5", "keys: {a: {type: int, max: 5}}", "a: 6", "a: 5", "", ""},
		{"no-match", "dev.yaml:1", "match b+", "keys: {a: {pattern: b+}}", "a: c", "a: bb", "", ""},
		{"not-same", "live.yaml:1", "live has another value than dev", "keys: {a: {same: true}}", "a: b", "a: c", "", ""},
		{"not-different", "live.yaml:1", "the same value as dev", "keys: {a: {differ: true}}", "a: b", "a: b", "", ""},
		{"duplicate-key", "dev.yaml:2", "twice", "keys: {a: int}", "a: 1\na: 2", "a: 1", "", ""},
		{"extra-key", "dev.yaml:2", "does not know", "extra: refuse\nkeys: {a: int, c: {type: int, only: live}}", "a: 1\nbbbb: 2", "a: 1", "", ""},
		{"shared-secret", "live.yaml:1", "the same secret", "keys: {token: {required: true}}", "token: abcdefghijklmnop", "token: abcdefghijklmnop", "", ""},
		{"placeholder", "dev.yaml:1", "example", "keys: {token: {required: true}}", "token: change-me", "token: abcdefghijklmnop", "", ""},
		{"short-secret", "live.yaml:1", "12 letters", "keys: {token: {required: true}}", "token: abc", "token: abcd", "", ""},
		{"loopback", "live.yaml:1", "machine itself", "keys: {u: url}", "u: 'http://localhost:80'", "u: 'http://127.0.0.1:80/x'", "", ""},
		{"yaml-trap", "dev.yaml:1", "YAML 1.1", "keys: {a: string}", "a: no", "a: 'no'", "", ""},
		{"unresolved", "x.env:1", "a variable", "keys: {A: string}", "", "A: x", "x.env", "A=$B"},
		{"unknown-key", "dev.yaml:2", "is it LOG_LEVEL?", "keys: {a: int, LOG_LEVEL: {only: live}}", "a: 1\nLOGLEVEL: x", "a: 1\nLOG_LEVEL: x", "", ""},
		{"deprecated", "dev.yaml:1", "use b", "keys: {a: {deprecated: use b, only: dev}}", "a: x", "", "", ""},
		{"wrong-place", "live.yaml:1", "dev only", "keys: {a: {only: dev}}", "a: x", "a: y", "", ""},
		{"stray-space", "dev.yaml:1", "space", "keys: {a: string}", "a: 'x '", "a: x", "", ""},
		{"repeated", "x.yaml:1", "in dev.yaml", "keys: {a: string}", "a: x", "a: y", "x.yaml", "a: x"},
		{"gap", "dev.yaml:1", "not set in live", "", "a: x", "", "", ""},
	} {
		seen[x.code] = true
		more := []string{}
		if x.name != "" {
			more = []string{x.name, x.more}
		}
		got := Run(load(t, x.keys, x.dev, x.live, more...))
		got = slices.DeleteFunc(got, func(f Finding) bool { return f.Code == "gap" && x.code != "gap" })
		if len(got) != 1 || got[0].Code != x.code {
			t.Errorf("%s: %+v", x.code, got)
			continue
		}
		if at := got[0].File + ":" + string(rune('0'+got[0].Line)); at != x.where || !strings.Contains(got[0].Text, x.text) || got[0].Level != level(x.code) {
			t.Errorf("%s: at %s: %s", x.code, at, got[0].Text)
		}
	}
	for _, c := range Codes {
		if !seen[c.Code] || c.Title == "" || c.Why == "" || c.Fix == "" {
			t.Errorf("%s is not tested or not explained", c.Code)
		}
	}
}

func TestSecretsStayHidden(t *testing.T) {
	s := load(t, "keys: {token: {pattern: '[a-z]+', type: string}, pass_key: string, api_key: {type: int, max: 5}}", "token: HUSH-1\npassword: hush no\napi_key: 77123", "token: 0644\npassword: hush no\napi_key: hush")
	for _, f := range Run(s) {
		for _, w := range []string{"HUSH", "hush", "77123", "0644"} {
			if strings.Contains(f.Text, w) {
				t.Errorf("%s tells %q: %s", f.Code, w, f.Text)
			}
		}
	}
}

func TestStars(t *testing.T) {
	s := load(t, "keys: {'services.*.port': {type: port, required: true}, 'services.*.name': string}", "services: {a: {port: 1, name: x}, b: {name: y}, c: {port: x}}", "")
	if got := Run(s); codes(slices.DeleteFunc(got, func(f Finding) bool { return f.Code == "gap" })) != "wrong-type missing" {
		t.Errorf("%+v", got)
	}
}

func TestNear(t *testing.T) {
	for _, x := range []struct {
		a, b string
		want int
	}{{"port", "prt", 1}, {"host", "hots", 2}, {"a", "abcd", 3}, {"same", "same", 0}} {
		if got := slips(x.a, x.b); got != x.want {
			t.Errorf("%s %s: %d", x.a, x.b, got)
		}
	}
}

func TestLooks(t *testing.T) {
	for s, want := range map[string]bool{"changeme": true, "CHANGE_ME": true, "<your key>": true, "xxxx": true, "your-api-key": true, "todo": true, "todolist": false, "change": false, "mykeyboard": false} {
		if placeholder(s) != want {
			t.Errorf("placeholder %q", s)
		}
	}
	for s, want := range map[string]bool{"localhost": true, "127.0.0.1:80": true, "redis://:x@localhost:6379/0": true, "http://[::1]/": true, "::1": true, "localhost.example.com": false, "a localhost": false, "192.0.2.1": false} {
		if loopback(s) != want {
			t.Errorf("loopback %q", s)
		}
	}
}

func TestWorst(t *testing.T) {
	if Worst(nil) != "" || Worst([]Finding{{Level: Info}, {Level: Warn}}) != Warn {
		t.Error("worst")
	}
	s := load(t, "", "a: 1", "a: 1")
	if fs := One(s.Schema, s.Envs[0]); len(fs) != 0 {
		t.Errorf("%+v", fs)
	}
}
