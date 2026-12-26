package toml

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func same(t *testing.T, cases map[string]string) {
	t.Helper()
	for src, want := range cases {
		d, err := Parse(src)
		if err != nil {
			t.Errorf("%q: %v", src, err)
			continue
		}
		b, _ := json.Marshal(d.Root.Plain())
		if string(b) != want {
			t.Errorf("%q\n got %s\nwant %s", src, b, want)
		}
	}
}

func refuses(t *testing.T, cases map[string]string) {
	t.Helper()
	for src, want := range cases {
		if d, err := Parse(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v %+v, want %q", src, err, d, want)
		}
	}
}

func TestPairs(t *testing.T) {
	same(t, map[string]string{
		"": `{}`,
		"a = 1 # one\r\n\r\nb.c = 'x'\nb.\"d e\" = true":             `{"a":1,"b":{"c":"x","d e":true}}`,
		"l = [1, [2], # c\n 'x',\n]\nt = { a = 1, b.c = 2 }\ne = {}": `{"e":{},"l":[1,[2],"x"],"t":{"a":1,"b":{"c":2}}}`,
		"3.14 = 1": `{"3":{"14":1}}`,
	})
	refuses(t, map[string]string{
		"a": "a = is expected", "a = ": "a value is expected", "a = 1 b = 2": "a new line", "= 1": "a key is expected", "a = 1\na = 2": "line 2, column 1: a is set already", "a = 1\na.b = 2": "a is set already",
		"a = [1 2]": "a comma or ]", "a = {b = 1,\n}": "one line", "a = {b = 1": "a comma or }", "a = hello": "texts need quotes", "a.b = 1\na = 2": "set already", "a = \xff": "UTF-8", "a = 1 # \x01": "control",
		"a = " + strings.Repeat("[", 200): "too deep", "a = {b = 1}\na.c = 2": "set already", "é = 1": "in quotes",
	})
}

func TestTables(t *testing.T) {
	same(t, map[string]string{
		"[a.b]\nx = 1\n[a]\ny = 2\n[ c . 'd' ]":                      `{"a":{"b":{"x":1},"y":2},"c":{"d":{}}}`,
		"[[p]]\nn = 1\n[p.q]\nr = 2\n[[p]]\n[[p.s]]\nn = 3\n[[p.s]]": `{"p":[{"n":1,"q":{"r":2}},{"s":[{"n":3},{}]}]}`,
		"[f]\na.b = 1\n[f.a.c]\nx = 1":                               `{"f":{"a":{"b":1,"c":{"x":1}}}}`,
	})
	refuses(t, map[string]string{
		"[a]\n[a]": "a is set already", "[a": "closing ]", "[[a]": "closing ]", "a = 1\n[a]": "set already", "[a]\nb = 1\n[a.b]": "a.b is set", "a = {}\n[a.b]": "set already", "a = [1]\n[[a]]": "set already",
		"[a]\nb.c = 1\n[a.b]": "set already", "[a.b.c]\n[a]\nb.d = 1": "set already", "[[a]]\n[a]": "set already", "[]": "a key",
	})
}

func TestValues(t *testing.T) {
	same(t, map[string]string{
		"a = [1_000, +5, -0, 0xDE_ad, 0o17, 0b11, 1.5, 1e3, -2.5E-1, 6_0.0_1]":                               `{"a":[1000,5,0,57005,15,3,1.5,1000,-0.25,60.01]}`,
		"a = [1979-05-27T07:32:00Z, 1979-05-27 07:32:00.5-07:00, 1979-05-27t07:32:00, 1979-05-27, 07:32:00]": `{"a":["1979-05-27T07:32:00Z","1979-05-27T07:32:00.5-07:00","1979-05-27T07:32:00","1979-05-27","07:32:00"]}`,
		"a = [inf, -inf, +nan]": `{"a":["inf","-inf","nan"]}`,
	})
	refuses(t, map[string]string{
		"a = 007": "no value", "a = 1__0": "no value", "a = 1.": "no value", "a = .5": "no value", "a = 9999999999999999999": "64 bits", "a = 1e999": "too large", "a = 2026-02-30": "no value",
		"a = 7:32:00": "no value", "a = --inf": "no number", "a = +0x1": "no value", "a = True": "no value",
	})
}

func TestTexts(t *testing.T) {
	same(t, map[string]string{
		`a = "x\t\"\u00e9\U0001F600"`:             `{"a":"x\t\"é😀"}`,
		`a = 'C:\x'`:                              `{"a":"C:\\x"}`,
		"a = \"\"\"\nx\n\"y\" \\\n   z\"\"\"\"\"": `{"a":"x\n\"y\" z\"\""}`,
		"a = '''\nx\\\n'y''''":                    `{"a":"x\\\n'y'"}`,
		"a = \"\"\nb = ''''''":                    `{"a":"","b":""}`,
	})
	refuses(t, map[string]string{
		"a = \"x\ny\"": "never closed on this line", `a = "\q"`: "backslash", `a = "\u12"`: "4 hex", `a = "\uD800"`: "4 hex", "a = '''x": "three quotes", "a = \"\x01\"": "control", `"""a""" = 1`: "over lines", `a = "\`: "backslash",
	})
}

func TestPlaces(t *testing.T) {
	d, err := Parse("[a]\n  b = 1\nc = [\n  2]")
	if err != nil {
		t.Fatal(err)
	}
	a := d.Root.Get("a")
	if b, two := a.Items[0], a.Get("c").Get("0"); a.Line != 1 || b.Line != 2 || b.Col != 3 || b.Value.Col != 7 || two.Line != 4 {
		t.Errorf("%+v %+v", b, two)
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"a = 1\n[b]\nc.d = ['x', \"\"\"y\"\"\"]", "[[a]]\nb = {c = 2026-01-01}"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if d, err := Parse(s); (d == nil) == (err == nil) {
			t.Error("neither a file nor a mistake")
		}
	})
}

// The time to read a file must grow with its size, not with the square.
func TestLarge(t *testing.T) {
	var b strings.Builder
	for i := range 200000 {
		fmt.Fprintf(&b, "k%d = 1\n", i)
	}
	start := time.Now()
	d, err := Parse(b.String())
	if err != nil || len(d.Root.Items) != 200000 {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 30*time.Second {
		t.Error("it took", took)
	}
}
