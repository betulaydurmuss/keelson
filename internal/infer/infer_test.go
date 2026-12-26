package infer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/tree"
	"github.com/betulaydurmuss/keelson/internal/yaml"
)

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

func nodes(es []tree.Entry) []*tree.Node {
	var out []*tree.Node
	for _, e := range es {
		out = append(out, e.Value)
	}
	return out
}

func write(envs []schema.Env) string {
	var out []string
	for _, e := range envs {
		s := e.Name + "=" + strings.Join(e.Files, ",")
		if e.Live {
			s += "!"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func TestDiscover(t *testing.T) {
	dir := t.TempDir()
	if _, err := Discover(dir); err == nil {
		t.Error("found files in an empty folder")
	}
	for _, n := range []string{".env", ".env.prod", ".env.example", "config/base.yaml", "config/prod.yaml", "config/dev.toml", "readme.md", "package.json"} {
		put(t, dir, n, "")
	}
	envs, err := Discover(dir)
	if got := write(envs); err != nil || got != "local=config/base.yaml,.env dev=config/base.yaml,config/dev.toml prod=config/base.yaml,.env.prod,config/prod.yaml!" {
		t.Error(got, err)
	}
}

func TestNamed(t *testing.T) {
	envs, err := Named([]string{"a=x.yaml,y.env", "prod=z.toml"})
	if got := write(envs); err != nil || got != "a=x.yaml,y.env prod=z.toml!" {
		t.Error(got, err)
	}
	if _, err := Named([]string{"a"}); err == nil {
		t.Error("took a name without files")
	}
}

func TestTypes(t *testing.T) {
	d, err := yaml.Parse("port: [80, 443]\ndb_host: [db, 192.0.2.1]\nn: [1, 2]\nf: [1, 2.5]\nb: [true, false]\nd: [5s, 1m]\nu: ['http://a/', 'http://b/']\nm: [a@example.com]\ns: [1MB, 2KiB]\nt: [abc, d]\nl: [[a], [b]]\nmix: [1, a]\nempty: ['']\nwhen: ['2026-01-02']")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"port": "port", "db_host": "host", "n": "int", "f": "number", "b": "bool", "d": "duration", "u": "url", "m": "email", "s": "size", "t": "string", "l": "list", "mix": "any", "empty": "string", "when": "string"}
	for _, e := range d.Root.Items {
		n := e.Value.Items
		if got := Type(e.Key, nodes(n)); got != want[e.Key] {
			t.Errorf("%s: %s, want %s", e.Key, got, want[e.Key])
		}
	}
}

// The schema that is written fits the files it was made from.
func TestSchema(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "a.env", "PORT=80\nAPI_TOKEN=abcdefghijklmn\nLOG=debug\nNO=1")
	put(t, dir, "p.env", "PORT=443\nAPI_TOKEN=opqrstuvwxyzab\nLOG=info")
	put(t, dir, "keelson.yaml", "environments: {dev: a.env, prod: {files: [p.env], live: true}}")
	s, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	text := Schema(s)
	for _, w := range []string{"  PORT: {type: port, required: true}\n", "  API_TOKEN: {type: string, required: true, secret: true}\n", `  "NO": {type: int}`, "    live: true\n"} {
		if !strings.Contains(text, w) {
			t.Errorf("no %q in\n%s", w, text)
		}
	}
	put(t, dir, "keelson.yaml", text)
	if s, err = project.Load(dir); err != nil {
		t.Fatal(err)
	}
	if fs := check.Run(s); check.Worst(fs) != check.Info {
		t.Errorf("%+v", fs)
	}
}
