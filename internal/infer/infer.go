// Package infer writes a first schema from the files that are there.
package infer

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/schema"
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
