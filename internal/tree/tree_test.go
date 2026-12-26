package tree

import (
	"reflect"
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

func TestOver(t *testing.T) {
	below := table("a", "1", "b", table("c", "2", "d", "3"), "e", "4")
	above := table("b", table("d", "30", "x", "5"), "e", table("f", "6"))
	var hidden []string
	got := Over(below, above, func(path string, b, a *Node) { hidden = append(hidden, path+":"+b.Text+">"+a.Text) })
	if s := write(got); s != "a=1 b.c=2 b.d=30 b.x=5 e.f=6" {
		t.Error(s)
	}
	if s := strings.Join(hidden, " "); s != "b.d:3>30 e:4>" {
		t.Error(s)
	}
	if write(below) != "a=1 b.c=2 b.d=3 e=4" {
		t.Error("the lower tree changed")
	}
}

func TestEqual(t *testing.T) {
	five := &Node{Kind: Int, Text: "5"}
	loose := &Node{Kind: String, Text: "5", Loose: true}
	if Equal(five, scalar("5")) || !Equal(five, loose) || !Equal(table("a", "1", "b", "2"), table("b", "2", "a", "1")) || Equal(table("a", "1"), table("b", "1")) {
		t.Error("equal")
	}
}

func TestPlain(t *testing.T) {
	n := table("a", &Node{Kind: Int, Text: "5"}, "b", &Node{Kind: Bool, Text: "true"}, "c", &Node{}, "d", &Node{Kind: List, Items: []Entry{{Key: "0", Value: &Node{Kind: Float, Text: "1.5"}}}})
	want := map[string]any{"a": int64(5), "b": true, "c": nil, "d": []any{1.5}}
	if got := n.Plain(); !reflect.DeepEqual(got, want) {
		t.Errorf("%#v", got)
	}
}
