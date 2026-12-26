// Package schema says what settings there are: their type, where they are
// needed and which files make up an environment.
package schema

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

// Files are the names a schema can have, in the order they are looked for.
var Files = []string{"keelson.yaml", "keelson.yml", "keelson.json", "keelson.toml"}

// Env is an environment: files that are laid over each other. A name that
// ends with a question mark may be missing.
type Env struct {
	Name  string   `json:"name"`
	Files []string `json:"files"`
	// Live environments serve real users and are checked more strictly.
	Live bool `json:"live"`
}

// Rule is what holds for a setting.
type Rule struct {
	Path        string   `json:"path"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Only        []string `json:"only,omitempty"` // environments it belongs to
	Default     string   `json:"default,omitempty"`
	HasDefault  bool     `json:"hasDefault,omitempty"`
	Values      []string `json:"values,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	Min         string   `json:"min,omitempty"`
	Max         string   `json:"max,omitempty"`
	Secret      bool     `json:"secret,omitempty"`
	Same        bool     `json:"same,omitempty"`
	Differ      bool     `json:"differ,omitempty"`
	Deprecated  string   `json:"deprecated,omitempty"`
	Description string   `json:"description,omitempty"`
	Example     string   `json:"example,omitempty"`
	Line        int      `json:"line"`

	keys    []string
	pattern *regexp.Regexp
}

// Schema is a schema file.
type Schema struct {
	File  string  `json:"file"`
	Envs  []Env   `json:"environments"`
	Rules []*Rule `json:"rules"`
	// Extra says what happens to settings without a rule: warn, allow or
	// refuse.
	Extra string `json:"extra"`
}

// Extras are the values of Extra.
var Extras = []string{"warn", "allow", "refuse"}

func wrong(n *tree.Node, format string, args ...any) error {
	return &tree.Error{Line: n.Line, Col: n.Col, Msg: fmt.Sprintf(format, args...)}
}

func wrongKey(e tree.Entry, format string, args ...any) error {
	return &tree.Error{Line: e.Line, Col: e.Col, Msg: fmt.Sprintf(format, args...)}
}

// Read makes a schema of a file.
func Read(doc *tree.Doc) (*Schema, error) {
	for _, n := range doc.Notes {
		if n.Code == tree.Duplicate {
			return nil, &tree.Error{Line: n.Line, Col: n.Col, Msg: n.Text}
		}
	}
	s := &Schema{Extra: "warn"}
	if doc.Root.Kind != tree.Map {
		return nil, wrong(doc.Root, "a schema is a map with environments and keys")
	}
	for _, e := range doc.Root.Items {
		var err error
		switch e.Key {
		case "environments":
			err = s.environments(e.Value)
		case "keys":
			err = s.rules(e.Value)
		case "extra":
			if s.Extra = e.Value.Text; !slices.Contains(Extras, s.Extra) {
				err = wrong(e.Value, "extra is one of %s", strings.Join(Extras, ", "))
			}
		default:
			err = wrongKey(e, "%q means nothing here; there are environments, keys and extra", e.Key)
		}
		if err != nil {
			return nil, err
		}
	}
	return s, s.names(doc.Root)
}

var envName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,40}$`)

// environments reads a map of names to files, or to a map with files and
// live.
func (s *Schema) environments(n *tree.Node) error {
	if n.Kind != tree.Map || len(n.Items) == 0 {
		return wrong(n, "environments is a map from names to lists of files")
	}
	for _, e := range n.Items {
		if !envName.MatchString(e.Key) {
			return wrongKey(e, "%q is no name for an environment; use letters, digits, - and _", e.Key)
		}
		env := Env{Name: e.Key}
		files := e.Value
		if files.Kind == tree.Map {
			for _, f := range files.Items {
				if f.Key != "files" && f.Key != "live" {
					return wrongKey(f, "%q means nothing here; an environment has files and live", f.Key)
				}
			}
			live := files.Get("live")
			if live != nil && live.Kind != tree.Bool {
				return wrong(live, "live is true or false")
			}
			env.Live = live != nil && live.Text == "true"
			if files = files.Get("files"); files == nil {
				return wrongKey(e, "%s has no files", e.Key)
			}
		}
		var err error
		if env.Files, err = texts(files, "files"); err != nil {
			return err
		}
		if len(env.Files) == 0 {
			return wrongKey(e, "%s has no files", e.Key)
		}
		s.Envs = append(s.Envs, env)
	}
	return nil
}

// texts reads a list of scalars, or a single one.
func texts(n *tree.Node, what string) ([]string, error) {
	if n.Kind == tree.String {
		return []string{n.Text}, nil
	}
	if n.Kind != tree.List {
		return nil, wrong(n, "%s is a list", what)
	}
	var out []string
	for _, e := range n.Items {
		if e.Value.Kind == tree.List || e.Value.Kind == tree.Map || e.Value.Kind == tree.Null {
			return nil, wrong(e.Value, "%s is a list of plain values", what)
		}
		out = append(out, e.Value.Text)
	}
	return out, nil
}

// names checks that rules speak of environments that exist.
func (s *Schema) names(root *tree.Node) error {
	if len(s.Envs) == 0 {
		return wrong(root, "the schema names no environments")
	}
	for _, r := range s.Rules {
		for _, o := range r.Only {
			if !slices.ContainsFunc(s.Envs, func(e Env) bool { return e.Name == o }) {
				return &tree.Error{Line: r.Line, Col: 1, Msg: fmt.Sprintf("%s: there is no environment %q", r.Path, o)}
			}
		}
	}
	return nil
}

func (s *Schema) rules(n *tree.Node) error {
	if n.Kind != tree.Map {
		return wrong(n, "keys is a map from paths to rules")
	}
	for _, e := range n.Items {
		r := &Rule{Path: e.Key, Line: e.Line, Type: "string"}
		var err error
		if r.keys, err = tree.Split(e.Key); err != nil {
			return wrongKey(e, "%v", err)
		}
		if i := slices.Index(r.keys, "**"); i >= 0 && i < len(r.keys)-1 {
			return wrongKey(e, "** can only stand at the end of a path")
		}
		switch e.Value.Kind {
		case tree.String: // only the type
			r.Type = e.Value.Text
			err = r.checkType(e.Value)
		case tree.Map:
			err = r.read(e.Value)
		case tree.Null:
		default:
			err = wrong(e.Value, "a rule is a type or a map")
		}
		if err != nil {
			return err
		}
		if e.Value.Get("secret") == nil {
			r.Secret = Secretive(r.keys)
		}
		if err := r.agree(e); err != nil {
			return err
		}
		s.Rules = append(s.Rules, r)
	}
	return nil
}

func (r *Rule) checkType(n *tree.Node) error {
	if !slices.Contains(Types, r.Type) {
		return wrong(n, "%q is no type; there are %s", r.Type, strings.Join(Types, ", "))
	}
	return nil
}

// read reads the fields of a rule.
func (r *Rule) read(n *tree.Node) error {
	for _, e := range n.Items {
		v := e.Value
		var err error
		flag := func(to *bool) {
			if *to = v.Text == "true"; v.Kind != tree.Bool {
				err = wrong(v, "%s is true or false", e.Key)
			}
		}
		text := func(to *string) {
			if *to = v.Text; v.Kind == tree.List || v.Kind == tree.Map || v.Kind == tree.Null {
				err = wrong(v, "%s is a plain value", e.Key)
			}
		}
		switch e.Key {
		case "type":
			text(&r.Type)
			if err == nil {
				err = r.checkType(v)
			}
		case "required":
			flag(&r.Required)
		case "secret":
			flag(&r.Secret)
		case "same":
			flag(&r.Same)
		case "differ":
			flag(&r.Differ)
		case "only":
			r.Only, err = texts(v, e.Key)
		case "values":
			r.Values, err = texts(v, e.Key)
		case "default":
			r.HasDefault = true
			if v.Kind == tree.List || v.Kind == tree.Map {
				r.Default = Compact(v)
			} else {
				text(&r.Default)
			}
		case "min":
			text(&r.Min)
		case "max":
			text(&r.Max)
		case "deprecated":
			text(&r.Deprecated)
		case "description":
			text(&r.Description)
		case "example":
			text(&r.Example)
		case "pattern":
			if text(&r.Pattern); err == nil {
				if r.pattern, err = regexp.Compile(`^(?:` + r.Pattern + `)$`); err != nil {
					err = wrong(v, "pattern: %v", err)
				}
			}
		default:
			err = wrongKey(e, "%q means nothing in a rule", e.Key)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// agree refuses rules that contradict themselves.
func (r *Rule) agree(e tree.Entry) error {
	if r.Same && r.Differ {
		return wrongKey(e, "%s cannot be the same and differ", r.Path)
	}
	for _, l := range []string{r.Min, r.Max} {
		if _, ok := r.measure(l); l != "" && !ok {
			return wrongKey(e, "%s: %q is no limit for %s", r.Path, l, r.Type)
		}
	}
	if r.HasDefault && r.Type != "list" && r.Type != "map" {
		if p := r.Check(&tree.Node{Kind: tree.String, Text: r.Default, Loose: true}); len(p) > 0 {
			return wrongKey(e, "%s: its own default does not fit: %s", r.Path, p[0].Text)
		}
	}
	return nil
}

// In tells whether a setting belongs to an environment.
func (r *Rule) In(env string) bool { return len(r.Only) == 0 || slices.Contains(r.Only, env) }

// Literal tells whether a rule is about one path.
func (r *Rule) Literal() bool {
	return !slices.Contains(r.keys, "*") && !slices.Contains(r.keys, "**")
}
