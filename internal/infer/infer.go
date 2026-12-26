// Package infer writes a first schema from the files that are there.
package infer

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/tree"
)

// known are names of environments, in the order they come in a schema.
var known = []string{"local", "dev", "development", "test", "testing", "qa", "staging", "preprod", "live", "prod", "production"}

var isLive = []string{"live", "prod", "production"}

// Discover finds files that are named after environments, in a folder and
// in its config folders.
func Discover(dir string) ([]schema.Env, error) {
	by := map[string][]string{}
	var common []string
	for _, sub := range []string{".", "config", "conf", "env", "deploy"} {
		es, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			continue
		}
		for _, e := range es {
			name := filepath.ToSlash(filepath.Join(sub, e.Name()))
			if e.IsDir() || project.Format(name) == "" || slices.Contains(schema.Files, e.Name()) {
				continue
			}
			parts := strings.FieldsFunc(strings.ToLower(e.Name()), func(r rune) bool { return r == '.' || r == '-' || r == '_' })
			if slices.ContainsFunc(parts, func(p string) bool { return p == "example" || p == "sample" || p == "template" }) {
				continue
			}
			i := slices.IndexFunc(known, func(k string) bool { return slices.Contains(parts, k) })
			switch {
			case i >= 0:
				by[known[i]] = append(by[known[i]], name)
			case slices.Contains(parts, "base") || slices.Contains(parts, "common") || slices.Contains(parts, "default"):
				common = append(common, name)
			case e.Name() == ".env":
				by["local"] = append(by["local"], name)
			}
		}
	}
	var out []schema.Env
	for _, k := range known {
		if by[k] != nil {
			out = append(out, schema.Env{Name: k, Files: append(slices.Clone(common), by[k]...), Live: slices.Contains(isLive, k)})
		}
	}
	if out == nil {
		return nil, errors.New("no files are named after an environment, such as .env.prod or config/dev.yaml; name them: keelson init dev=a.yaml prod=a.yaml,b.yaml")
	}
	return out, nil
}

// Named reads environments given as name=file,file.
func Named(args []string) ([]schema.Env, error) {
	var out []schema.Env
	for _, a := range args {
		name, files, ok := strings.Cut(a, "=")
		if !ok || name == "" || files == "" {
			return nil, errors.New("write environments as name=file,file")
		}
		out = append(out, schema.Env{Name: name, Files: strings.Split(files, ","), Live: slices.Contains(isLive, name)})
	}
	return out, nil
}

var (
	unitSuffix = regexp.MustCompile(`^[0-9.]+[KMGT]i?B$`)
	hostKey    = regexp.MustCompile(`(?i)(?:^|[_.-])host(?:name)?$`)
	portKey    = regexp.MustCompile(`(?i)(?:^|[_.-])port$`)
	plainName  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)
)

// Type guesses the type of a setting from its name and all its values.
func Type(path string, values []*tree.Node) string {
	fits := func(t string) bool {
		r := &schema.Rule{Type: t}
		return !slices.ContainsFunc(values, func(n *tree.Node) bool { return len(r.Check(n)) > 0 })
	}
	some := slices.ContainsFunc(values, func(n *tree.Node) bool { return n.Text != "" || n.Kind == tree.List || n.Kind == tree.Map })
	switch {
	case !some:
		return "string"
	case portKey.MatchString(path) && fits("port"):
		return "port"
	case hostKey.MatchString(path) && fits("host"):
		return "host"
	}
	for _, t := range []string{"int", "number", "bool", "duration", "url", "email"} {
		if fits(t) {
			return t
		}
	}
	if !slices.ContainsFunc(values, func(n *tree.Node) bool { return !unitSuffix.MatchString(n.Text) }) {
		return "size"
	}
	for _, t := range []string{"string", "time", "map"} {
		if fits(t) {
			return t
		}
	}
	if !slices.ContainsFunc(values, func(n *tree.Node) bool { return n.Kind != tree.List }) {
		return "list"
	}
	return "any"
}

// Schema writes a schema for a project whose schema has no rules yet.
func Schema(s *project.Snapshot) string {
	var b strings.Builder
	b.WriteString("environments:\n")
	for _, e := range s.Schema.Envs {
		b.WriteString("  " + e.Name + ":\n    files: [")
		for i, f := range e.Files {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(quote(f))
		}
		b.WriteString("]\n")
		if e.Live {
			b.WriteString("    live: true\n")
		}
	}
	b.WriteString("\nkeys:\n")
	values, order := map[string][]*tree.Node{}, []tree.Leaf{}
	for _, e := range s.Envs {
		for _, u := range s.Schema.Units(e.Root) {
			if values[u.Path] == nil {
				order = append(order, u)
			}
			values[u.Path] = append(values[u.Path], u.Node)
		}
	}
	for _, u := range order {
		b.WriteString("  " + quote(u.Path) + ": {type: " + Type(u.Path, values[u.Path]))
		if len(values[u.Path]) == len(s.Envs) {
			b.WriteString(", required: true")
		}
		if schema.Secretive(u.Keys) {
			b.WriteString(", secret: true")
		}
		b.WriteString("}\n")
	}
	if len(order) == 0 {
		return strings.TrimSuffix(b.String(), "\n") + " {}\n"
	}
	return b.String()
}

func quote(s string) string {
	if plainName.MatchString(s) && !slices.Contains([]string{"true", "false", "null", "yes", "no", "on", "off"}, strings.ToLower(s)) {
		return s
	}
	return strconv.Quote(s)
}
