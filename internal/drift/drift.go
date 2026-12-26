// Package drift lays the environments side by side.
package drift

import (
	"slices"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/tree"
)

// States of a row.
const (
	Same    = "same"
	Differs = "differs"
	Gap     = "gap" // not set everywhere it belongs
)

// States of a cell.
const (
	Set     = "set"
	Default = "default" // the schema fills it in
	Unset   = "unset"
	Outside = "outside" // it does not belong here, and is not there
)

// Cell is a setting in one environment.
type Cell struct {
	Env   string `json:"env"`
	State string `json:"state"`
	Text  string `json:"text,omitempty"` // without secrets
	Kind  string `json:"kind,omitempty"`
	File  string `json:"file,omitempty"`
	Line  int    `json:"line,omitempty"`
	// Level is the worst finding about it.
	Level string `json:"level,omitempty"`

	node *tree.Node
}

// Row is a setting in all environments.
type Row struct {
	Path   string `json:"path"`
	State  string `json:"state"`
	Secret bool   `json:"secret,omitempty"`
	// Rule is the path of the rule, empty for none.
	Rule  string `json:"rule,omitempty"`
	Type  string `json:"type,omitempty"`
	Level string `json:"level,omitempty"`
	Cells []Cell `json:"cells"`

	keys []string
	rule *schema.Rule
}

// Build makes the rows of a project, those with rules first and in the
// order of the schema.
func Build(s *project.Snapshot, found []check.Finding) []Row {
	rows := collect(s)
	order := map[*schema.Rule]int{nil: len(s.Schema.Rules)}
	for i, r := range s.Schema.Rules {
		order[r] = i
	}
	slices.SortStableFunc(rows, func(a, b *Row) int { return order[a.rule] - order[b.rule] })
	out := make([]Row, 0, len(rows))
	for _, r := range rows {
		r.judge()
		out = append(out, *r)
	}
	return out
}

func collect(s *project.Snapshot) []*Row {
	var rows []*Row
	by := map[string]*Row{}
	row := func(keys []string) *Row {
		path := tree.Join(keys...)
		if by[path] == nil {
			r := &Row{Path: path, keys: keys, rule: s.Schema.Rule(keys), Secret: s.Schema.Secret(keys)}
			if r.rule != nil {
				r.Rule, r.Type = r.rule.Path, r.rule.Type
			}
			for _, e := range s.Envs {
				r.Cells = append(r.Cells, empty(r.rule, e.Name))
			}
			by[path] = r
			rows = append(rows, r)
		}
		return by[path]
	}
	for i, e := range s.Envs {
		for _, u := range s.Schema.Units(e.Root) {
			text, _ := s.Schema.Show(u.Keys, u.Node)
			row(u.Keys).Cells[i] = Cell{Env: e.Name, State: Set, Text: text, Kind: u.Kind.String(), File: u.File, Line: u.Line, node: u.Node}
		}
		for _, r := range s.Schema.Rules {
			for _, keys := range r.Places(e.Root) {
				if schema.At(e.Root, keys) == nil && (r.Literal() || r.Required) {
					row(keys)
				}
			}
		}
	}
	return rows
}

// empty is the cell of a setting that is not set.
func empty(r *schema.Rule, env string) Cell {
	switch {
	case r != nil && !r.In(env):
		return Cell{Env: env, State: Outside}
	case r != nil && r.HasDefault:
		c := Cell{Env: env, State: Default, Text: r.Default}
		if c.node = (&tree.Node{Kind: tree.String, Text: r.Default, Loose: true}); r.Secret {
			c.Text = schema.Hidden
		}
		return c
	}
	return Cell{Env: env, State: Unset}
}

// judge finds the state of a row.
func (r *Row) judge() {
	r.State = Same
	var first *tree.Node
	for _, c := range r.Cells {
		switch {
		case c.State == Outside:
		case c.State == Unset:
			r.State = Gap
			return
		case first == nil:
			first = c.node
		case !tree.Equal(first, c.node):
			r.State = Differs
		}
	}
}
