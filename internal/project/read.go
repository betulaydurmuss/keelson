package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/dotenv"
	"github.com/betulaydurmuss/keelson/internal/toml"
	"github.com/betulaydurmuss/keelson/internal/tree"
	"github.com/betulaydurmuss/keelson/internal/yaml"
)

const maxFile = 4 << 20

// Format tells the format of a file by its name, empty if it has none of
// those known.
func Format(name string) string {
	base := strings.ToLower(filepath.Base(name))
	switch ext := filepath.Ext(base); {
	case base == ".env" || strings.HasPrefix(base, ".env.") || ext == ".env":
		return "env"
	case ext == ".yaml" || ext == ".yml":
		return "yaml"
	case ext == ".toml" || ext == ".json":
		return ext[1:]
	}
	return ""
}

// Parse reads the text of a file in a format.
func Parse(format, src string) (*tree.Doc, error) {
	var d *tree.Doc
	var err error
	switch format {
	case "env":
		d, err = dotenv.Parse(src)
	case "toml":
		d, err = toml.Parse(src)
	case "json":
		if err = validJSON(src); err == nil {
			d, err = yaml.Parse(src)
		}
	case "yaml":
		d, err = yaml.Parse(src)
	default:
		return nil, errors.New("the name of the file does not tell its format; there are .env, .yaml, .toml and .json")
	}
	if err != nil {
		return nil, err
	}
	if d.Root.Kind == tree.Null { // an empty file
		d.Root.Kind = tree.Map
	}
	if d.Root.Kind != tree.Map {
		return nil, &tree.Error{Line: d.Root.Line, Col: d.Root.Col, Msg: "settings are a map from names to values, this is a " + d.Root.Kind.String()}
	}
	return d, nil
}

// validJSON is stricter than YAML, which reads JSON as well.
func validJSON(src string) error {
	var v any
	err := json.Unmarshal([]byte(strings.TrimPrefix(src, "\ufeff")), &v)
	var syn *json.SyntaxError
	if errors.As(err, &syn) {
		before := src[:max(0, min(int(syn.Offset)-1, len(src)))]
		return &tree.Error{Line: 1 + strings.Count(before, "\n"), Col: len(before) - strings.LastIndex(before, "\n"), Msg: syn.Error()}
	}
	return err
}

// ReadFile reads a file with settings.
func ReadFile(name string) (*tree.Doc, error) {
	info, err := os.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("this is not a file")
	}
	if info.Size() > maxFile {
		return nil, fmt.Errorf("the file is larger than %d MiB", maxFile>>20)
	}
	b, err := os.ReadFile(name) //nolint:gosec // a file the schema names
	if err != nil {
		return nil, err
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return nil, errors.New("this is not a text file")
	}
	return Parse(Format(name), string(b))
}

func missing(err error) bool { return errors.Is(err, fs.ErrNotExist) }
