package dotenv

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

func read(t *testing.T, src string) *tree.Doc {
	t.Helper()
	d, err := Parse(src)
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	return d
}

func TestParse(t *testing.T) {
	d := read(t, "\ufeff# top\r\nA=1\r\nexport B = two words  # comment\r\n\r\n  C=a#b\nD=\nE='x # $A'\nF=\"line\\n\\\"two\\\"\nthree\" # end\nG=`raw \\n`\nh.i-j=k")
	want := []string{"1", "two words", "a#b", "", "x # $A", "line\n\"two\"\nthree", `raw \n`, "k"}
	if len(d.Root.Items) != len(want) {
		t.Fatalf("%+v", d.Root.Items)
	}
	for i, e := range d.Root.Items {
		if e.Value.Text != want[i] || !e.Value.Loose {
			t.Errorf("%s: %q, want %q", e.Key, e.Value.Text, want[i])
		}
	}
	if g := d.Root.Items[6]; g.Key != "G" || g.Line != 10 || g.Value.Col != 3 {
		t.Errorf("%+v", g)
	}
}

func TestDuplicates(t *testing.T) {
	d := read(t, "A=1\nA=2")
	if d.Root.Get("A").Text != "2" || len(d.Notes) != 1 || d.Notes[0].Line != 2 {
		t.Errorf("%+v", d)
	}
}

func TestMistakes(t *testing.T) {
	for src, want := range map[string]string{"1A=x": "line 1, column 1: a name", "\nA": "line 2, column 2: a = is expected", "A=\"x\nB=1": "line 1, column 3: the quote", "A='x' y": "nothing may follow"} {
		if _, err := Parse(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", src, err)
		}
	}
}
