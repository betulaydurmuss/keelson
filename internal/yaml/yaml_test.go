package yaml

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/keelson/internal/tree"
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

func TestBlocks(t *testing.T) {
	same(t, map[string]string{
		"":                   `null`,
		"# only a comment\n": `null`,
		"a: 1\nb:\n  c: x y\n  d:\n\n  e: 2\nf: g # h\n":                          `{"a":1,"b":{"c":"x y","d":null,"e":2},"f":"g"}`,
		"%YAML 1.2\n---\na: b\n...\n":                                             `{"a":"b"}`,
		"a:\n- 1\n- 2\nb:\n  - x: 1\n    y: 2\n  -\n    z: 3\n  - - p\n    - q\n": `{"a":[1,2],"b":[{"x":1,"y":2},{"z":3},["p","q"]]}`,
		"- a\n-\n- b: c":                        `["a",null,{"b":"c"}]`,
		"\"a b\": 1\n'c''d' : 2\nhttp://x: y:z": `{"a b":1,"c'd":2,"http://x":"y:z"}`,
		"a: one\n  two\n\n  three\nb: 1":        `{"a":"one two\nthree","b":1}`,
		"a:\r\n  b: 1\r\n":                      `{"a":{"b":1}}`,
		"a: x#y\nb: -1\n":                       `{"a":"x#y","b":-1}`,
		"--- text":                              `"text"`,
	})
}

func TestScalars(t *testing.T) {
	same(t, map[string]string{
		"[1, -2, +3, 0x1F, 0o17, 007, 1.50, 1e3, .5, 6.]":      `[1,-2,3,31,15,7,1.5,1000,0.5,6]`,
		"[true, False, NULL, ~, yes, 1_000, 1.2.3, 0x, 12:30]": `[true,false,null,null,"yes","1_000","1.2.3","0x","12:30"]`,
	})
}

func TestLiterals(t *testing.T) {
	same(t, map[string]string{
		"a: |\n  x\n    y\n\n  z\n\nb: 1":                   `{"a":"x\n  y\n\nz\n","b":1}`,
		"a: |-\n  x\nb: |+\n  y\n\n":                        `{"a":"x","b":"y\n\n"}`,
		"a: >\n  one\n  two\n\n  three\n    four\n  five\n": `{"a":"one two\nthree\n  four\nfive\n"}`,
		"a: |2\n    x\n  y\n":                               `{"a":"  x\ny\n"}`,
		"- |\n x\n- >- # c\n y\n z":                         `["x\n","y z"]`,
		"a: |\nb: 1":                                        `{"a":"","b":1}`,
	})
	same(t, map[string]string{"a: |\n  \n\n  x\nb: |-\n   \n": `{"a":"\n\nx\n","b":""}`})
	refuses(t, map[string]string{"a: |x\n  b": "only + or -"})
}

func TestFlow(t *testing.T) {
	same(t, map[string]string{
		"a: [1, 'b, c', {d: e, \"f\":2, g}, [], {},]\nh: {i: http://x/y?z=1}": `{"a":[1,"b, c",{"d":"e","f":2,"g":null},[],{}],"h":{"i":"http://x/y?z=1"}}`,
		"{\n\t\"a\": \"\\u00e9 \\ud83d\\ude00\", # c\n\t\"b\": [\n1\n]}":      `{"a":"é 😀","b":[1]}`,
		`a: "x\ty\\ \x41 \
   z"`: `{"a":"x\ty\\ A z"}`,
		"a: \"one \n  two\n\n  three\"\nb: 'it''s'": `{"a":"one two\nthree","b":"it's"}`,
	})
	refuses(t, map[string]string{
		"a: [1, 2": "closing ] is missing", "a: [1 2, {b}": "closing ]", "a: {b:1}": "space after the colon", "a: [b: 1]": "{key: value}", `a: "\q"`: "means nothing", "a: 'b": "never closed",
		"a: [1] 2": "nothing may follow", `a: "b" c`: "nothing may follow", `a: "\u12"`: "hex digits", "a: \"b\nc\"": "has to be indented", "a: [}]": "cannot start with }", "{[a]: 1}": "only a text",
	})
}

func TestAnchors(t *testing.T) {
	same(t, map[string]string{
		"base: &b\n  x: 1\n  y: 2\ndev:\n  <<: *b\n  y: 3\nlist: [&s a, *s]": `{"base":{"x":1,"y":2},"dev":{"x":1,"y":3},"list":["a","a"]}`,
		"a: &a {x: 1}\nb: &b {x: 2, z: 3}\nc:\n  <<: [*a, *b]":               `{"a":{"x":1},"b":{"x":2,"z":3},"c":{"x":1,"z":3}}`,
		"a: !!str 5\nb: !!str\nc: &e\nd: *e":                                 `{"a":"5","b":"","c":null,"d":null}`,
	})
	bomb := "a0: &a0 [x,x,x,x,x,x,x,x,x,x]\n"
	for _, i := range []string{"1", "2", "3", "4", "5", "6"} {
		prev := string(i[0] - 1)
		bomb += "a" + i + ": &a" + i + " [" + strings.TrimSuffix(strings.Repeat("*a"+prev+",", 10), ",") + "]\n"
	}
	refuses(t, map[string]string{bomb: "too much", "&a &b x": "one anchor", "a: *b": "no such anchor", "a: !Ref x": "not supported", "a:\n  <<: 1": "takes a map", "- &a b: 1": "line above"})
}

func TestMistakes(t *testing.T) {
	refuses(t, map[string]string{
		"a:\n\tb: 1": "line 2, column 1: YAML does not take tabs", "a: 1\n  b: 2": "line 2, column 3: a key cannot stand here", "a:\n  b: 1\n c: 2": "indented further", "a: b: c": "second key on this line",
		"a: - b": "line of its own", "a: 1\nb": "a key with a colon", "a: 1\n---\nb: 2": "second document", "a: @x": "cannot start with @", "? a\n: b": "not supported", "a: \xff": "UTF-8",
		"- a\nb: 1": "does not belong", strings.Repeat("[", 200): "too deep", "a:\n    b: 1\n      c: 2": "cannot stand here", "a:\n  - b: 1\n     c: 2": "cannot stand here",
	})
}

func TestNotes(t *testing.T) {
	d, err := Parse("a:\n  - x: no\n    v: 3.10\nmode: 0644\nat: 12:30\nok: [\"no\", 1.0, 10.5]\nb: 1\nb: 2\n")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range d.Notes {
		got = append(got, n.Code+" "+n.Path)
	}
	if s := strings.Join(got, ", "); s != "yaml-trap a.0.x, yaml-trap a.0.v, yaml-trap mode, yaml-trap at, duplicate-key b" || d.Notes[1].Line != 3 || d.Notes[1].Col != 8 {
		t.Errorf("%s %+v", s, d.Notes[1])
	}
	if d.Root.Get("b").Text != "2" || d.Root.Get("mode").Kind != tree.Int {
		t.Error("values")
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"a: 1\nb:\n  - c: |\n      x\n", "{a: [b, 'c'], \"d\": &e f}", "a: >-\n  b\n\n   c", "- &a x\n- *a", "a: \"b\n  c\\\n d\""} {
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
		fmt.Fprintf(&b, "k%d: v\n", i)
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
