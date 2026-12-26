package schema

import (
	"strings"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

// Compact writes a value on one line.
func Compact(n *tree.Node) string {
	switch n.Kind {
	case tree.List, tree.Map:
		var out []string
		for _, e := range n.Items {
			v := Compact(e.Value)
			if n.Kind == tree.Map {
				v = e.Key + ": " + v
			}
			out = append(out, v)
		}
		if n.Kind == tree.Map {
			return "{" + strings.Join(out, ", ") + "}"
		}
		return "[" + strings.Join(out, ", ") + "]"
	case tree.Null:
		return "null"
	}
	return n.Text
}
