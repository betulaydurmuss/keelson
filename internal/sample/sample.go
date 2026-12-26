// Package sample writes files for people from a schema: an example to copy
// and a table of all settings.
package sample

import (
	"regexp"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/schema"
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
