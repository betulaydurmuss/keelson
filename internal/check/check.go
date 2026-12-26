package check

import (
	"cmp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/tree"
)

// Finding is something that is wrong.
type Finding struct {
	Code  string `json:"code"`
	Level string `json:"level"`
	// Env is empty when a finding is about several.
	Env  string `json:"env,omitempty"`
	Path string `json:"path,omitempty"`
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
	Text string `json:"text"`
}

type checker struct {
	sch   *schema.Schema
	names []name
	out   []Finding
}

func (c *checker) add(code, env, path string, at *tree.Node, text string) {
	f := Finding{Code: code, Level: level(code), Env: env, Path: path, Text: text}
	if at != nil {
		f.File, f.Line = at.File, at.Line
	}
	c.out = append(c.out, f)
}

// Run checks a project.
func Run(s *project.Snapshot) []Finding {
	c := &checker{sch: s.Schema, names: names(s.Schema)}
	for _, e := range s.Envs {
		c.env(e)
	}
	c.across(s.Envs)
	return c.sorted()
}

// One checks a single environment.
func One(s *schema.Schema, e *project.Env) []Finding {
	c := &checker{sch: s, names: names(s)}
	c.env(e)
	return c.sorted()
}

var ranks = map[string]int{Bad: 0, Warn: 1, Info: 2}

func (c *checker) sorted() []Finding {
	slices.SortStableFunc(c.out, func(a, b Finding) int {
		return cmp.Or(ranks[a.Level]-ranks[b.Level], strings.Compare(a.File, b.File), a.Line-b.Line)
	})
	if c.out == nil {
		return []Finding{}
	}
	return c.out
}

// Worst returns the highest level among findings, empty for none.
func Worst(fs []Finding) string {
	for _, l := range []string{Bad, Warn, Info} {
		if slices.ContainsFunc(fs, func(f Finding) bool { return f.Level == l }) {
			return l
		}
	}
	return ""
}

func (c *checker) env(e *project.Env) {
	c.files(e)
	units := c.sch.Units(e.Root)
	for _, u := range units {
		c.unit(e, u)
	}
	c.missing(e)
	c.repeated(e)
}

// files reports what the readers said.
func (c *checker) files(e *project.Env) {
	for _, f := range e.Files {
		at := &tree.Node{File: f.Name}
		if f.Missing && !f.Optional {
			c.add("no-file", e.Name, "", at, "there is no file "+f.Name)
		}
		if f.Err != nil {
			at.Line = tree.Line(f.Err)
			c.add("unreadable", e.Name, "", at, f.Err.Error())
		}
		for _, n := range f.Notes {
			text := n.Text
			if keys, err := tree.Split(n.Path); err == nil && n.Code == tree.Trap && c.sch.Secret(keys) {
				text = "readers of YAML do not agree on this value; quote it"
			}
			c.add(n.Code, e.Name, n.Path, &tree.Node{File: f.Name, Line: n.Line}, text)
		}
	}
}

// unit checks one setting.
func (c *checker) unit(e *project.Env, u tree.Leaf) {
	r := c.sch.Rule(u.Keys)
	if r == nil {
		c.unknown(e, u)
	} else {
		c.value(e, u, r)
	}
	for _, l := range append(u.Leaves(), u) {
		c.look(e, u.Path, append(slices.Clone(u.Keys), l.Keys...), l.Node, r)
	}
}

func (c *checker) value(e *project.Env, u tree.Leaf, r *schema.Rule) {
	for _, p := range r.Check(u.Node) {
		text := p.Text
		if shown, hidden := c.sch.Show(u.Keys, u.Node); !hidden && p.Code != schema.Empty {
			text = clip(shown) + ": " + text
		}
		c.add(p.Code, e.Name, u.Path, u.Node, text)
	}
	if r.Deprecated != "" {
		c.add("deprecated", e.Name, u.Path, u.Node, r.Deprecated)
	}
	if !r.In(e.Name) {
		c.add("wrong-place", e.Name, u.Path, u.Node, "it belongs to "+strings.Join(r.Only, ", ")+" only")
	}
}

func clip(s string) string {
	if rs := []rune(s); len(rs) > 60 {
		return string(rs[:57]) + "..."
	}
	return s
}

// missing looks for required settings that are not there.
func (c *checker) missing(e *project.Env) {
	for _, r := range c.sch.Rules {
		if !r.Required || r.HasDefault || !r.In(e.Name) {
			continue
		}
		for _, keys := range r.Places(e.Root) {
			if schema.At(e.Root, keys) != nil {
				continue
			}
			at := schema.At(e.Root, keys[:len(keys)-1])
			if at == nil || at.File == "" {
				at = &tree.Node{File: e.Files[len(e.Files)-1].Name}
			}
			c.add("missing", e.Name, tree.Join(keys...), at, "it is required, and not set")
		}
	}
}

// repeated finds values that hide the same value.
func (c *checker) repeated(e *project.Env) {
	for _, o := range e.Overs {
		if tree.Equal(o.Below, o.Above) {
			c.add("repeated", e.Name, o.Path, o.Above, "it has the same value in "+o.Below.File)
		}
	}
}
