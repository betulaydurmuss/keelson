package schema

import (
	"slices"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

// matches compares a path with that of the rule. With part, the rule may
// go on after it.
func (r *Rule) matches(keys []string, part bool) bool {
	for i, k := range r.keys {
		if k == "**" {
			return len(keys) >= i && (part || len(keys) > i)
		}
		if i == len(keys) {
			return part
		}
		if k != "*" && plain(k) != keys[i] {
			return false
		}
	}
	return len(keys) == len(r.keys)
}

// plain is the key a part of a path stands for: "*" in quotes is a star.
func plain(k string) string {
	if k == `"*"` {
		return "*"
	}
	return k
}

func (r *Rule) stars() int {
	n := 0
	for _, k := range r.keys {
		switch k {
		case "*":
			n++
		case "**":
			n += 100
		}
	}
	return n
}

// Rule finds the rule for a path, the one with the fewest stars.
func (s *Schema) Rule(keys []string) *Rule {
	var best *Rule
	for _, r := range s.Rules {
		if r.matches(keys, false) && (best == nil || r.stars() < best.stars()) {
			best = r
		}
	}
	return best
}

// Units lists the settings of a tree: scalars, and lists and maps that are
// one value because a rule says so. Lists are, unless a rule looks inside.
func (s *Schema) Units(root *tree.Node) []tree.Leaf {
	var out []tree.Leaf
	var walk func(n *tree.Node, keys []string)
	walk = func(n *tree.Node, keys []string) {
		if len(keys) > 0 {
			r := s.Rule(keys)
			inside := slices.ContainsFunc(s.Rules, func(r *Rule) bool { return len(r.keys) > len(keys) && r.matches(keys, true) })
			if len(n.Items) == 0 || r != nil && (r.Type == "map" || r.Type == "list" || r.Type == "any" && !strings.HasSuffix(r.Path, "**")) || n.Kind == tree.List && !inside {
				k := slices.Clone(keys)
				out = append(out, tree.Leaf{Keys: k, Path: tree.Join(k...), Node: n})
				return
			}
		}
		for _, e := range n.Items {
			walk(e.Value, append(keys, e.Key))
		}
	}
	walk(root, nil)
	return out
}

// Places finds the paths a rule asks for in a tree. A star stands for
// every key that is there.
func (r *Rule) Places(root *tree.Node) [][]string {
	out := [][]string{nil}
	for i, k := range r.keys {
		if k == "**" {
			return nil
		}
		var next [][]string
		for _, p := range out {
			if k != "*" {
				next = append(next, append(slices.Clone(p), plain(k)))
				continue
			}
			n := At(root, p)
			if n == nil || i == len(r.keys)-1 {
				continue
			}
			for _, e := range n.Items {
				next = append(next, append(slices.Clone(p), e.Key))
			}
		}
		out = next
	}
	return out
}

// At returns what is under a path, nil if there is nothing.
func At(root *tree.Node, keys []string) *tree.Node {
	for _, k := range keys {
		if root = root.Get(k); root == nil {
			return nil
		}
	}
	return root
}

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
