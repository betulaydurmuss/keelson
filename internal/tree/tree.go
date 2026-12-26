// Package tree is what all file formats are read into: values with the
// place they were written at.
package tree

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Kind is the kind of a value.
type Kind int

// Kinds of values.
const (
	Null Kind = iota
	Bool
	Int
	Float
	String
	Time
	List
	Map
)

var kindNames = []string{"null", "bool", "int", "number", "string", "time", "list", "map"}

func (k Kind) String() string { return kindNames[k] }

// MarshalText writes the name of a kind.
func (k Kind) MarshalText() ([]byte, error) { return []byte(k.String()), nil }

// Node is a value. Text holds scalars in one spelling: numbers without
// underscores, true and false in small letters.
type Node struct {
	Kind  Kind
	Text  string
	Items []Entry // of maps and lists, in the order of the file
	File  string
	Line  int
	Col   int
	// Loose values come from a format without types, so that "8080" may
	// be a number.
	Loose bool

	// places finds keys in large maps. Only Set changes it, so that trees
	// can be read by several at once.
	places map[string]int
}

// Entry is a value under its key. In lists the key is the position.
type Entry struct {
	Key   string
	Line  int
	Col   int
	Value *Node
}

// Get returns the value under a key, nil if there is none.
func (n *Node) Get(key string) *Node {
	if n == nil {
		return nil
	}
	if i := n.find(key); i >= 0 {
		return n.Items[i].Value
	}
	return nil
}

// find returns the place of a key, -1 if it is not there.
func (n *Node) find(key string) int {
	if n.Kind == List {
		if i, err := strconv.Atoi(key); err == nil && i >= 0 && i < len(n.Items) && n.Items[i].Key == key {
			return i
		}
		return -1
	}
	if n.places != nil && len(n.places) == len(n.Items) {
		if i, ok := n.places[key]; ok {
			return i
		}
		return -1
	}
	for i := range n.Items {
		if n.Items[i].Key == key {
			return i
		}
	}
	return -1
}

const small = 16 // entries that are searched one by one

// Set puts a value under a key and tells whether the key is new.
func (n *Node) Set(e Entry) bool {
	if len(n.Items) > small && len(n.places) != len(n.Items) {
		n.places = make(map[string]int, 2*len(n.Items))
		for i := range n.Items {
			n.places[n.Items[i].Key] = i
		}
	}
	if i := n.find(e.Key); i >= 0 {
		n.Items[i] = e
		return false
	}
	if n.places != nil {
		n.places[e.Key] = len(n.Items)
	}
	n.Items = append(n.Items, e)
	return true
}

// Size counts a node and everything below it.
func (n *Node) Size() int {
	total := 1
	for _, e := range n.Items {
		total += e.Value.Size()
	}
	return total
}

// Note is something a reader noticed that does not stop it.
type Note struct {
	Code string
	Line int
	Col  int
	Path string
	Text string
}

// Codes of notes.
const (
	Duplicate  = "duplicate-key"
	Trap       = "yaml-trap"
	Unresolved = "unresolved"
)

// Doc is a file that was read.
type Doc struct {
	Root  *Node
	Notes []Note
}

// Error is a mistake at a place in a file.
type Error struct {
	Line int
	Col  int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Col, e.Msg) }

// Name writes the file into all nodes below n.
func (n *Node) Name(file string) {
	n.File = file
	for _, e := range n.Items {
		e.Value.Name(file)
	}
}

// Join writes a path. Keys that hold a dot, a star or nothing are quoted.
func Join(keys ...string) string {
	out := make([]string, len(keys))
	for i, k := range keys {
		if k == "" || strings.ContainsAny(k, ".*\"\\\n") {
			k = strconv.Quote(k)
		}
		out[i] = k
	}
	return strings.Join(out, ".")
}

// Split reads a path. A star is returned as it is; a quoted one comes with
// its quotes, so that the two stay apart.
func Split(path string) ([]string, error) {
	var out []string
	for rest := path; ; {
		key := ""
		if strings.HasPrefix(rest, `"`) {
			q, err := strconv.QuotedPrefix(rest)
			if err != nil {
				return nil, fmt.Errorf("path %.60q has a quote without an end", path)
			}
			rest = rest[len(q):]
			if key, err = strconv.Unquote(q); err != nil {
				return nil, fmt.Errorf("path %.60q: %w", path, err)
			}
			if key == "*" || key == "**" {
				key = q
			}
		} else {
			i := strings.IndexByte(rest, '.')
			if i < 0 {
				i = len(rest)
			}
			key, rest = rest[:i], rest[i:]
			if key == "" {
				return nil, fmt.Errorf("path %.60q has an empty part", path)
			}
		}
		out = append(out, key)
		if rest == "" {
			return out, nil
		}
		if rest[0] != '.' {
			return nil, fmt.Errorf("path %.60q goes on after a quote", path)
		}
		rest = rest[1:]
	}
}

// Leaf is a scalar, or a map or list without anything in it.
type Leaf struct {
	Keys []string
	Path string
	*Node
}

// Leaves lists what is in a tree, in order.
func (n *Node) Leaves() []Leaf {
	var out []Leaf
	var walk func(n *Node, keys []string)
	walk = func(n *Node, keys []string) {
		if len(n.Items) == 0 {
			if len(keys) > 0 {
				k := append([]string(nil), keys...)
				out = append(out, Leaf{k, Join(k...), n})
			}
			return
		}
		for _, e := range n.Items {
			walk(e.Value, append(keys, e.Key))
		}
	}
	walk(n, nil)
	return out
}

// Over lays one tree over another: maps are joined key by key, everything
// else is replaced. Neither is changed. replaced is called with the path,
// the value below and the one that hides it.
func Over(below, above *Node, replaced func(path string, below, above *Node)) *Node {
	return over(below, above, nil, replaced)
}

func over(below, above *Node, keys []string, replaced func(string, *Node, *Node)) *Node {
	if below == nil || below.Kind != Map || above.Kind != Map {
		if below != nil && replaced != nil && len(keys) > 0 {
			replaced(Join(keys...), below, above)
		}
		return above
	}
	out := *below
	out.Items, out.places = append([]Entry(nil), below.Items...), nil
	for _, e := range above.Items {
		e.Value = over(below.Get(e.Key), e.Value, append(keys, e.Key), replaced)
		out.Set(e)
	}
	return &out
}

// Equal tells whether two values are the same, wherever they were written.
func Equal(a, b *Node) bool {
	if a.Kind != b.Kind && !a.Loose && !b.Loose || a.Text != b.Text || len(a.Items) != len(b.Items) {
		return false
	}
	for _, e := range a.Items {
		o := b.Get(e.Key)
		if o == nil || !Equal(e.Value, o) {
			return false
		}
	}
	return true
}

// Plain returns a tree as maps, slices and scalars of Go.
func (n *Node) Plain() any {
	switch n.Kind {
	case Null:
		return nil
	case Bool:
		return n.Text == "true"
	case Int:
		if i, err := strconv.ParseInt(n.Text, 10, 64); err == nil {
			return i
		}
	case Float:
		if f, err := strconv.ParseFloat(n.Text, 64); err == nil && f-f == 0 {
			return f
		}
	case List:
		out := make([]any, 0, len(n.Items))
		for _, e := range n.Items {
			out = append(out, e.Value.Plain())
		}
		return out
	case Map:
		out := map[string]any{}
		for _, e := range n.Items {
			out[e.Key] = e.Value.Plain()
		}
		return out
	}
	return n.Text
}

// Line returns the line an error of a reader is about, 0 if unknown.
func Line(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Line
	}
	return 0
}
