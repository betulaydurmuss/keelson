package check

import (
	"net"
	"net/url"
	"regexp"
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
