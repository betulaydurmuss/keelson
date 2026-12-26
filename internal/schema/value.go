package schema

import (
	"fmt"
	"math"
	"net"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

// Types are the types of settings.
var Types = []string{"string", "int", "number", "bool", "port", "url", "host", "email", "duration", "size", "time", "list", "map", "any"}

// Codes of problems with a value.
const (
	WrongType  = "wrong-type"
	Empty      = "empty"
	NotAllowed = "not-allowed"
	OutOfRange = "out-of-range"
	NoMatch    = "no-match"
)

// Problem is what is wrong with a value. The text does not hold the value.
type Problem struct {
	Code string
	Text string
}

var (
	filled   = regexp.MustCompile(`\$\{[^}]*\}|\$[A-Za-z_][A-Za-z0-9_]*`)
	number   = regexp.MustCompile(`^[-+]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][-+]?[0-9]+)?$`)
	integer  = regexp.MustCompile(`^[-+]?[0-9]+$`)
	hostname = regexp.MustCompile(`^(?:[A-Za-z0-9_](?:[A-Za-z0-9_-]{0,61}[A-Za-z0-9_])?\.)*[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?\.?$`)
	size     = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?) ?(?:([KMGTkmgt])(i?))?[Bb]?$`)
)

// Check tells what is wrong with a value. A value that is filled in later,
// such as ${PORT}, is taken as it is.
func (r *Rule) Check(n *tree.Node) []Problem {
	if n.Kind == tree.String && filled.MatchString(n.Text) {
		return nil
	}
	if n.Kind == tree.Null || n.Text == "" && n.Kind == tree.String {
		if r.Required {
			return []Problem{{Empty, "it is needed, but empty"}}
		}
		return nil
	}
	if msg := r.fits(n); msg != "" {
		return []Problem{{WrongType, msg}}
	}
	var out []Problem
	if len(r.Values) > 0 {
		for _, v := range r.parts(n) {
			if !slices.Contains(r.Values, v) {
				out = append(out, Problem{NotAllowed, "it has to be one of " + strings.Join(r.Values, ", ")})
				break
			}
		}
	}
	if p := r.limits(n); p != "" {
		out = append(out, Problem{OutOfRange, p})
	}
	if r.pattern != nil {
		for _, v := range r.parts(n) {
			if !r.pattern.MatchString(v) {
				out = append(out, Problem{NoMatch, "it does not match " + r.Pattern})
				break
			}
		}
	}
	return out
}

// parts are the values limits by name or pattern apply to: those of a
// list, or the one.
func (r *Rule) parts(n *tree.Node) []string {
	if r.Type != "list" {
		return []string{n.Text}
	}
	var out []string
	if n.Kind == tree.String {
		for _, p := range strings.Split(n.Text, ",") {
			out = append(out, strings.TrimSpace(p))
		}
	}
	for _, e := range n.Items {
		out = append(out, Compact(e.Value))
	}
	return out
}

func article(k tree.Kind) string {
	switch k {
	case tree.Int:
		return "an int"
	case tree.Null:
		return "empty"
	}
	return "a " + k.String()
}

// fits compares a value with the type, and says what is wrong.
func (r *Rule) fits(n *tree.Node) string {
	s := n.Text
	text := n.Kind == tree.String
	isA := "it is " + article(n.Kind)
	switch r.Type {
	case "any":
		return ""
	case "map":
		if n.Kind != tree.Map {
			return isA + ", not a map"
		}
		return ""
	case "list":
		if n.Kind != tree.List && !n.Loose {
			return isA + ", not a list"
		}
		return ""
	case "string":
		if !text {
			hint := ""
			if n.Kind != tree.Map && n.Kind != tree.List {
				hint = "; put it in quotes"
			}
			return isA + ", not a string" + hint
		}
		return ""
	case "bool":
		if n.Kind == tree.Bool || n.Loose && (s == "true" || s == "false") {
			return ""
		}
		return "it is not true or false"
	case "int", "port":
		if n.Kind != tree.Int && (!n.Loose || !integer.MatchString(s)) {
			if text && !n.Loose && integer.MatchString(s) {
				return "it is a string; take the quotes away"
			}
			return "it is not a whole number"
		}
		if i, err := strconv.Atoi(s); r.Type == "port" && (err != nil || i < 1 || i > 65535) {
			return "a port lies between 1 and 65535"
		}
		return ""
	case "number":
		if n.Kind != tree.Int && n.Kind != tree.Float && (!n.Loose || !number.MatchString(s)) {
			return "it is not a number"
		}
		return ""
	case "size":
		if n.Kind != tree.Int && (!text || !size.MatchString(s)) {
			return "it is not a size such as 512KiB or 10MB"
		}
		return ""
	case "time":
		if n.Kind != tree.Time && (!text || !moment(s)) {
			return "it is not a time such as 2026-01-31 or 2026-01-31T09:00:00Z"
		}
		return ""
	}
	if !text {
		return isA + ", not a " + r.Type
	}
	return textual(r.Type, s)
}

func moment(s string) bool {
	for _, l := range []string{time.RFC3339, "2006-01-02T15:04:05", time.DateOnly, time.DateTime, time.TimeOnly} {
		if _, err := time.Parse(l, s); err == nil {
			return true
		}
	}
	return false
}

// textual checks types that are written as text in every format.
func textual(kind, s string) string {
	switch kind {
	case "url":
		if u, err := url.Parse(s); err != nil || u.Scheme == "" || u.Host == "" && u.Opaque == "" && u.Path == "" {
			return "it is not an address such as https://example.com"
		}
	case "host":
		if net.ParseIP(strings.Trim(s, "[]")) == nil && (!hostname.MatchString(s) || len(s) > 253 || number.MatchString(s)) {
			return "it is not the name or address of a host"
		}
	case "email":
		if a, err := mail.ParseAddress(s); err != nil || a.Address != s {
			return "it is not a mail address"
		}
	case "duration":
		if _, err := time.ParseDuration(s); err != nil {
			return "it is not a duration such as 30s or 1h30m"
		}
	}
	return ""
}

// measure turns a value or a limit into a number to compare.
func (r *Rule) measure(s string) (float64, bool) {
	switch r.Type {
	case "duration":
		d, err := time.ParseDuration(s)
		return float64(d), err == nil
	case "size":
		m := size.FindStringSubmatch(s)
		if m == nil {
			return 0, false
		}
		f, err := strconv.ParseFloat(m[1], 64)
		step := 1000.0
		if m[3] != "" {
			step = 1024
		}
		if m[2] != "" {
			f *= math.Pow(step, float64(1+strings.Index("KMGT", strings.ToUpper(m[2]))))
		}
		return f, err == nil
	case "bool", "map", "any", "time":
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}

// limits compares numbers by value, texts and lists by length.
func (r *Rule) limits(n *tree.Node) string {
	if r.Min == "" && r.Max == "" {
		return ""
	}
	var have float64
	unit := ""
	switch r.Type {
	case "int", "number", "port", "duration", "size":
		have, _ = r.measure(n.Text)
	case "list":
		have, unit = float64(len(r.parts(n))), " values"
	default:
		have, unit = float64(utf8.RuneCountInString(n.Text)), " letters"
	}
	if lo, ok := r.measure(r.Min); ok && have < lo {
		return fmt.Sprintf("it has to be at least %s%s", r.Min, unit)
	}
	if hi, ok := r.measure(r.Max); ok && have > hi {
		return fmt.Sprintf("it has to be at most %s%s", r.Max, unit)
	}
	return ""
}
