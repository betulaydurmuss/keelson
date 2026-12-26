package schema

import (
	"slices"
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/tree"
	"github.com/betulaydurmuss/keelson/internal/yaml"
)

func read(t *testing.T, src string) *Schema {
	t.Helper()
	d, err := yaml.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Read(d)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func value(t *testing.T, src string) *tree.Node {
	t.Helper()
	d, err := yaml.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return d.Root
}

func TestRead(t *testing.T) {
	s := read(t, `
environments:
  dev: .env.dev
  prod: {files: [base.yaml, "prod.yaml?"], live: true}
extra: refuse
keys:
  PORT: port
  log.level: {values: [debug, info], default: info, description: how much to tell}
  API_TOKEN: {required: true, min: 12, only: prod}
  PUBLIC_TOKEN: {secret: false}
  free:
`)
	if len(s.Envs) != 2 || !s.Envs[1].Live || s.Envs[0].Files[0] != ".env.dev" || s.Extra != "refuse" || len(s.Rules) != 5 {
		t.Fatalf("%+v", s)
	}
	port, level, token, public := s.Rules[0], s.Rules[1], s.Rules[2], s.Rules[3]
	if port.Type != "port" || !level.HasDefault || level.Default != "info" || !token.Secret || !token.In("prod") || token.In("dev") || public.Secret || port.Line != 7 {
		t.Errorf("%+v %+v %+v", port, level, token)
	}
}

func TestReadRefuses(t *testing.T) {
	for src, want := range map[string]string{
		"a": "a schema is a map", "keys: {}": "no environments", "environments: {dev: a}\nenv: 1": "line 2, column 1: \"env\" means nothing", "environments: []": "a map from names", "environments: {a b: x}": "no name",
		"environments: {a: {live: true}}": "no files", "environments: {a: {files: x, prod: 1}}": "files and live", "environments: {a: []}": "no files", "environments: {a: [[1]]}": "plain values",
		"environments: {a: {files: x, live: 1}}": "true or false", "environments: {a: x}\nextra: no": "extra is one of", "environments: {a: x, a: y}": "set twice",
	} {
		refuse(t, src, want)
	}
	for rule, want := range map[string]string{
		"{a: number!}": "no type", "{a: [1]}": "a type or a map", "{a: {requird: true}}": "means nothing in a rule", "{a: {required: 1}}": "true or false", "{a: {pattern: '('}}": "pattern", "{a..b: int}": "empty part",
		"{a: {same: true, differ: true}}": "cannot be", "{a: {only: [b]}}": `no environment "b"`, "{a: {type: int, min: x}}": "no limit", "{a: {type: int, default: x}}": "default does not fit", "{'**.a': int}": "at the end",
		"{a: {type: bool, max: 1}}": "no limit", "{a: {description: [x]}}": "plain value",
	} {
		refuse(t, "environments: {dev: x}\nkeys: "+rule, want)
	}
}

func refuse(t *testing.T, src, want string) {
	t.Helper()
	d, err := yaml.Parse(src)
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	if _, err := Read(d); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%q: %v, want %q", src, err, want)
	}
}

func TestValues(t *testing.T) {
	for _, x := range []struct{ rule, good, bad, code string }{
		{"{type: string}", "[x, '8080', '', ~, '${X}']", "[8080, true, 1.5, [a], {a: b}]", WrongType},
		{"{type: int}", "[0, -5, '${N}']", "[1.5, '5', x, true]", WrongType},
		{"{type: number}", "[0, 1.5]", "['5', x]", WrongType},
		{"{type: bool}", "[true, false]", "['true', yes, 1]", WrongType},
		{"{type: port}", "[1, 65535]", "[0, 65536, -1, '80']", WrongType},
		{"{type: url}", "['https://example.com/a', 'postgres://u:p@db/x', 'mailto:a@example.com', 'sqlite:///a.db']", "[example.com, '//x', 'http://', 5]", WrongType},
		{"{type: host}", "[localhost, db.example.com, 192.0.2.1, '2001:db8::1', my_db.local]", "['a b', '-x', 'http://a', '1234']", WrongType},
		{"{type: email}", "[a@example.com]", "[a, 'A <a@example.com>']", WrongType},
		{"{type: duration}", "[5s, 1h30m]", "['5', 5 s, 1d]", WrongType},
		{"{type: size}", "[10MB, 1.5 GiB, 512, 7k]", "[big, 5XB]", WrongType},
		{"{type: time}", "['2026-01-31', '2026-01-31T09:00:00Z', '09:30:00']", "['2026-02-30', soon]", WrongType},
		{"{type: list}", "[[], [a]]", "[a, {b: c}]", WrongType},
		{"{type: map}", "[{}, {a: b}]", "[a, [b]]", WrongType},
		{"{type: any}", "[a, 1, [b]]", "[]", ""},
		{"{values: [a, b]}", "[a, b]", "[c, A]", NotAllowed},
		{"{type: list, values: [a, b]}", "[[a, b], []]", "[[a, c]]", NotAllowed},
		{"{type: int, min: 1, max: 9}", "[1, 9]", "[0, 10]", OutOfRange},
		{"{type: duration, min: 1s, max: 1m}", "[1s, 60s]", "[999ms, 61s]", OutOfRange},
		{"{type: size, max: 1MiB}", "[1MB, 1048576]", "[1048577, 1G]", OutOfRange},
		{"{min: 3}", "[abc, éèê]", "[ab]", OutOfRange},
		{"{type: list, max: 1}", "[[a]]", "[[a, b]]", OutOfRange},
		{"{pattern: '[a-z]+'}", "[abc]", "[abc1]", NoMatch},
		{"{required: true}", "[a]", "['', ~]", Empty},
	} {
		r := read(t, "environments: {dev: x}\nkeys: {k: "+x.rule+"}").Rules[0]
		for _, e := range value(t, x.good).Items {
			if p := r.Check(e.Value); len(p) != 0 {
				t.Errorf("%s: %q is refused: %v", x.rule, e.Value.Text, p)
			}
		}
		for _, e := range value(t, x.bad).Items {
			if p := r.Check(e.Value); len(p) != 1 || p[0].Code != x.code {
				t.Errorf("%s: %q gives %v", x.rule, e.Value.Text, p)
			}
		}
	}
}

func TestLooseValues(t *testing.T) {
	s := read(t, "environments: {dev: x}\nkeys: {int: int, bool: bool, list: {type: list, values: [a, b]}, string: string, port: port}")
	for i, texts := range [][2]string{{"5", "x"}, {"true", "1"}, {"a, b", "a,c"}, {"5", ""}, {"80", "80a"}} {
		for j, s2 := range texts {
			if p := s.Rules[i].Check(&tree.Node{Kind: tree.String, Text: s2, Loose: true}); (len(p) > 0) != (j == 1 && s2 != "") {
				t.Errorf("%s: %q gives %v", s.Rules[i].Path, s2, p)
			}
		}
	}
}

func TestMatch(t *testing.T) {
	s := read(t, "environments: {dev: x}\nkeys: {a.b: int, a.*: bool, '**': any, 'x.*.y': port, l: {type: list}, 'm.*.n': int}")
	for path, want := range map[string]string{"a.b": "a.b", "a.c": "a.*", "a": "**", "x.1.y": "x.*.y", "x.1.z": "**"} {
		keys, _ := tree.Split(path)
		if got := s.Rule(keys); got == nil || got.Path != want {
			t.Errorf("%s: %+v", path, got)
		}
	}
	root := value(t, "l: [1, {a: 2}]\nm: [{n: 1}, {n: 2, o: [3]}]\nx: {p: {y: 1}, q: {}}\ne: {}")
	var got []string
	for _, u := range s.Units(root) {
		got = append(got, u.Path)
	}
	if g := strings.Join(got, " "); g != "l m.0.n m.1.n m.1.o x.p.y x.q e" {
		t.Error(g)
	}
	got = nil
	for _, p := range s.Rules[3].Places(root) {
		got = append(got, tree.Join(p...))
	}
	if !slices.Equal(got, []string{"x.p.y", "x.q.y"}) {
		t.Error(got)
	}
}

func TestSecrets(t *testing.T) {
	for name, want := range map[string]bool{"DB_PASSWORD": true, "apiKey": true, "API_KEY": true, "token": true, "JWT_SECRET_BASE64": true, "sessionKey": true, "KEYBOARD": false, "TOKEN_URL": false, "monkey": false, "PASSWORD_MIN_LENGTH": false, "public_key": false, "client-secret": true} {
		if Secretive([]string{"x", name}) != want {
			t.Error(name)
		}
	}
	s := read(t, "environments: {dev: x}\nkeys: {pin: {secret: true}, token: {secret: false}, users: {type: list}}")
	for src, want := range map[string]string{
		"pin: 1234": "(hidden)", "token: abc": "abc", "users: [{name: a, password: b}]": "[{name: a, password: (hidden)}]", "db: 'postgres://app:hush@db/x'": "postgres://app:(hidden)@db/x",
		"password: ''": "", "password: '${DB}'": "${DB}", "n: ~": "null", "all: {token: [a, b]}": "{token: [(hidden), (hidden)]}",
	} {
		e := value(t, src).Items[0]
		got, hidden := s.Show([]string{e.Key}, e.Value)
		if got != want || hidden != strings.Contains(want, Hidden) {
			t.Errorf("%s: %q %v", src, got, hidden)
		}
	}
}
