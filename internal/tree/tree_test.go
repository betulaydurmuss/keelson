package tree

import (
	"slices"
	"strings"
	"testing"
)

func scalar(text string) *Node { return &Node{Kind: String, Text: text} }

// table builds a map from keys and values in turn.
func table(kv ...any) *Node {
	n := &Node{Kind: Map}
	for i := 0; i < len(kv); i += 2 {
		v, ok := kv[i+1].(*Node)
		if !ok {
			v = scalar(kv[i+1].(string))
		}
		n.Set(Entry{Key: kv[i].(string), Value: v})
	}
	return n
}

func write(n *Node) string {
	var out []string
	for _, l := range n.Leaves() {
		out = append(out, l.Path+"="+l.Text)
	}
	return strings.Join(out, " ")
}

func TestPaths(t *testing.T) {
	for _, keys := range [][]string{{"a"}, {"a", "b c", "0"}, {"a.b", "c"}, {""}, {`q"`, "x"}, {"é"}} {
		got, err := Split(Join(keys...))
		if err != nil || !slices.Equal(got, keys) {
			t.Errorf("%q: %q %v", keys, got, err)
		}
	}
	if got, _ := Split(`a.*."*".**`); !slices.Equal(got, []string{"a", "*", `"*"`, "**"}) {
		t.Errorf("%q", got)
	}
	for _, s := range []string{"", ".", "a.", "a..b", `"a`, `"a"b`} {
		if got, err := Split(s); err == nil {
			t.Errorf("%q gave %q", s, got)
		}
	}
}

func TestLeaves(t *testing.T) {
	n := table("a", "1", "b", table("c", "2", "d.e", "3"), "f", table())
	if got := write(n); got != `a=1 b.c=2 b."d.e"=3 f=` {
		t.Error(got)
	}
	if n.Size() != 6 || n.Get("b").Get("c").Text != "2" || n.Get("x").Get("y") != nil {
		t.Error("size or get")
	}
}
