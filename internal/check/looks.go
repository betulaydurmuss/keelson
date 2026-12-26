package check

import (
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/tree"
)

// look finds values that fit their rule and are still suspicious.
func (c *checker) look(e *project.Env, path string, keys []string, n *tree.Node, r *schema.Rule) {
	if n.Kind != tree.String || n.Text == "" {
		return
	}
	if placeholder(n.Text) {
		c.add("placeholder", e.Name, path, n, "the value looks like one from an example")
	} else if e.Live && c.sch.Secret(keys) && len([]rune(n.Text)) < minSecret && !strings.Contains(n.Text, "$") {
		c.add("short-secret", e.Name, path, n, "the secret has less than 12 letters")
	}
	if e.Live && loopback(n.Text) && (r == nil || r.Example != n.Text) {
		c.add("loopback", e.Name, path, n, "it points at the machine itself")
	}
	if trimmed := strings.Trim(n.Text, " \t"); trimmed != n.Text && trimmed != "" && !strings.Contains(n.Text, "\n") {
		c.add("stray-space", e.Name, path, n, "the value starts or ends with a space")
	}
}

const minSecret = 12

var fake = regexp.MustCompile(`(?i)^(?:change[-_ ]?(?:me|it|this)|to[-_ ]?do|fix[-_ ]?me|tbd|replace[-_ ]?(?:me|this)|x{3,}|\*{3,}|\.{3}|<[^<>]+>|(?:your|my)[-_ ][a-z0-9_ -]*(?:key|token|secret|password|here)|placeholder|(?:put|insert)[-_ ].*here)$`)

func placeholder(s string) bool { return fake.MatchString(strings.TrimSpace(s)) }

// loopback tells whether a text names the machine it is read on.
func loopback(s string) bool {
	host := s
	if u, err := url.Parse(s); err == nil && u.Host != "" {
		host = u.Host
		if i := strings.LastIndexByte(host, '@'); i >= 0 {
			host = host[i+1:]
		}
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	return strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback()
}

// unknown reports a setting without a rule.
func (c *checker) unknown(e *project.Env, u tree.Leaf) {
	if c.sch.Extra == "allow" || len(c.sch.Rules) == 0 {
		return
	}
	code := "unknown-key"
	if c.sch.Extra == "refuse" {
		code = "extra-key"
	}
	text := "the schema does not know it"
	if near := c.near(e, u); near != "" {
		text += "; is it " + near + "?"
	}
	c.add(code, e.Name, u.Path, u.Node, text)
}

// name is a rule about one path, ready to be compared with others.
type name struct {
	path  string
	keys  []string
	lower string
	bare  string // without anything between the words
}

var joints = strings.NewReplacer("_", "", "-", "")

func names(s *schema.Schema) []name {
	var out []name
	for _, r := range s.Rules {
		if r.Literal() {
			keys, _ := tree.Split(r.Path) // it was read before
			low := strings.ToLower(r.Path)
			out = append(out, name{r.Path, keys, low, joints.Replace(low)})
		}
	}
	return out
}

// near finds the rule whose path is closest, and not set by the same file.
func (c *checker) near(e *project.Env, u tree.Leaf) string {
	low := strings.ToLower(u.Path)
	bare, best, at := joints.Replace(low), "", 3
	for _, n := range c.names {
		d := 0
		if n.bare != bare {
			d = slips(low, n.lower)
		}
		if d >= at || d*3 >= len(low) {
			continue
		}
		if there := schema.At(e.Root, n.keys); there == nil || there.File != u.File {
			best, at = n.path, d
		}
	}
	return best
}

// slips counts the letters to add, drop or change between two names.
func slips(a, b string) int {
	if len(a)-len(b) > 2 || len(b)-len(a) > 2 {
		return 3
	}
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		diag := row[0]
		row[0] = i + 1
		for j := range len(b) {
			change := diag
			if a[i] != b[j] {
				change++
			}
			diag = row[j+1]
			row[j+1] = min(change, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(b)]
}

// open tells whether nothing says where a setting belongs. Those the
// schema does not know are reported as such.
func (c *checker) open(r *schema.Rule) bool {
	if r == nil {
		return c.sch.Extra == "allow" || len(c.sch.Rules) == 0
	}
	return !r.Required && !r.HasDefault && len(r.Only) == 0 && r.Deprecated == ""
}

// across compares the environments with each other.
func (c *checker) across(envs []*project.Env) {
	type held struct {
		env *project.Env
		u   tree.Leaf
	}
	by, order := map[string][]held{}, []string{}
	for _, e := range envs {
		for _, u := range c.sch.Units(e.Root) {
			if by[u.Path] == nil {
				order = append(order, u.Path)
			}
			by[u.Path] = append(by[u.Path], held{e, u})
		}
	}
	for _, path := range order {
		hs := by[path]
		r := c.sch.Rule(hs[0].u.Keys)
		for i, h := range hs[1:] {
			same := slices.IndexFunc(hs[:i+1], func(o held) bool { return tree.Equal(o.u.Node, h.u.Node) })
			switch {
			case r != nil && r.Same && !tree.Equal(hs[0].u.Node, h.u.Node):
				c.add("not-same", "", path, h.u.Node, h.env.Name+" has another value than "+hs[0].env.Name)
			case same < 0 || h.u.Text == "" && len(h.u.Items) == 0:
			case r != nil && r.Differ:
				c.add("not-different", "", path, h.u.Node, h.env.Name+" has the same value as "+hs[same].env.Name)
			case c.sch.Secret(h.u.Keys) && (h.env.Live || hs[same].env.Live) && !strings.Contains(h.u.Text, "$") && (r == nil || !r.Same):
				c.add("shared-secret", "", path, h.u.Node, h.env.Name+" and "+hs[same].env.Name+" use the same secret")
			}
		}
		if len(hs) < len(envs) && c.open(r) {
			var without []string
			for _, e := range envs {
				if !slices.ContainsFunc(hs, func(h held) bool { return h.env == e }) {
					without = append(without, e.Name)
				}
			}
			c.add("gap", "", path, hs[0].u.Node, "it is not set in "+strings.Join(without, ", "))
		}
	}
}
