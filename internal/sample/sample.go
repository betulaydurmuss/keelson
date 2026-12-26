// Package sample writes files for people from a schema: an example to copy
// and a table of all settings.
package sample

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/tree"
)

var envKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// value is what an example shows for a setting, and whether it is real.
func value(r *schema.Rule) (string, bool) {
	switch {
	case r.Secret:
		return "", false
	case r.HasDefault:
		return r.Default, true
	case r.Example != "":
		return r.Example, true
	case len(r.Values) > 0:
		return r.Values[0], true
	}
	return "", false
}

// about says in a line what a setting takes.
func about(r *schema.Rule) string {
	out := []string{r.Type}
	if len(r.Values) > 0 {
		out = append(out, "one of "+strings.Join(r.Values, ", "))
	}
	if r.Min != "" {
		out = append(out, "at least "+r.Min)
	}
	if r.Max != "" {
		out = append(out, "at most "+r.Max)
	}
	if r.Required && !r.HasDefault {
		out = append(out, "required")
	}
	if r.Secret {
		out = append(out, "secret")
	}
	if len(r.Only) > 0 {
		out = append(out, "only in "+strings.Join(r.Only, ", "))
	}
	return strings.Join(out, ", ")
}

func used(s *schema.Schema, env string) []*schema.Rule {
	var out []*schema.Rule
	for _, r := range s.Rules {
		if r.Literal() && r.Deprecated == "" && (env == "" || r.In(env)) {
			out = append(out, r)
		}
	}
	return out
}

func comment(b *strings.Builder, indent string, r *schema.Rule) {
	for _, l := range strings.Split(strings.TrimSpace(r.Description), "\n") {
		if l != "" {
			b.WriteString(indent + "# " + l + "\n")
		}
	}
	b.WriteString(indent + "# " + about(r) + "\n")
}

// Env writes an example of a .env file. Settings whose path is no name for
// a variable are left out; their number is returned.
func Env(s *schema.Schema, env string) (string, int) {
	var b strings.Builder
	left := 0
	for _, r := range used(s, env) {
		if !envKey.MatchString(r.Path) {
			left++
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		comment(&b, "", r)
		v, _ := value(r)
		if strings.ContainsAny(v, " #'\"\\$\n\t`") {
			v = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "\n", `\n`, "\t", `\t`).Replace(v) + `"`
		}
		b.WriteString(r.Path + "=" + v + "\n")
	}
	return b.String(), left
}

// YAML writes an example of a YAML file with the settings nested.
func YAML(s *schema.Schema, env string) (string, error) {
	root := &branch{}
	for _, r := range used(s, env) {
		keys, err := tree.Split(r.Path)
		if err != nil {
			return "", err
		}
		if !root.put(keys, r) {
			return "", fmt.Errorf("%s is a value and a map in the schema", r.Path)
		}
	}
	var b strings.Builder
	root.write(&b, "")
	if b.Len() == 0 {
		return "", errors.New("the schema has no settings to write")
	}
	return b.String(), nil
}

type branch struct {
	key  string
	rule *schema.Rule
	subs []*branch
}

func (n *branch) put(keys []string, r *schema.Rule) bool {
	for _, k := range keys {
		if n.rule != nil {
			return false
		}
		var next *branch
		for _, s := range n.subs {
			if s.key == k {
				next = s
			}
		}
		if next == nil {
			next = &branch{key: k}
			n.subs = append(n.subs, next)
		}
		n = next
	}
	n.rule = r
	return len(n.subs) == 0
}

func (n *branch) write(b *strings.Builder, indent string) {
	for _, s := range n.subs {
		key := s.key
		if !envKey.MatchString(key) || traps[strings.ToLower(key)] {
			key = quote(key)
		}
		if s.rule == nil {
			b.WriteString(indent + key + ":\n")
			s.write(b, indent+"  ")
			continue
		}
		comment(b, indent, s.rule)
		b.WriteString(indent + strings.TrimRight(key+": "+scalar(s.rule), " ") + "\n")
	}
}

var traps = map[string]bool{"true": true, "false": true, "null": true, "yes": true, "no": true, "on": true, "off": true}

func quote(s string) string {
	b, _ := json.Marshal(s) // a string can always be written
	return string(b)
}

func scalar(r *schema.Rule) string {
	v, ok := value(r)
	switch r.Type {
	case "int", "number", "bool", "port":
		return v
	case "list", "map", "any":
		if ok {
			return v
		}
		return map[string]string{"list": "[]", "map": "{}"}[r.Type]
	}
	if !ok {
		return ""
	}
	return quote(v)
}

var cell = strings.NewReplacer("|", `\|`, "\n", " ", "<", "&lt;", "*", `\*`, "_", `\_`)

// Markdown writes a table of all settings.
func Markdown(s *schema.Schema) string {
	var b strings.Builder
	b.WriteString("| Setting | Takes | Default | What it is for |\n| --- | --- | --- | --- |\n")
	for _, r := range s.Rules {
		def := ""
		if r.HasDefault && !r.Secret {
			def = "`" + strings.ReplaceAll(r.Default, "|", `\|`) + "`"
		}
		text := cell.Replace(strings.TrimSpace(r.Description))
		if r.Deprecated != "" {
			text = strings.TrimSpace(text + " Deprecated: " + cell.Replace(r.Deprecated))
		}
		b.WriteString("| `" + r.Path + "` | " + cell.Replace(about(r)) + " | " + def + " | " + text + " |\n")
	}
	return b.String()
}
