package project

import (
	"testing"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

func TestFormats(t *testing.T) {
	for name, want := range map[string]string{".env": "env", ".env.prod": "env", "x/prod.env": "env", "a.YML": "yaml", "a.toml": "toml", "a.json": "json", "a.ini": "", "env": ""} {
		if got := Format(name); got != want {
			t.Errorf("%s: %q", name, got)
		}
	}
	for format, text := range map[string]string{"env": "A=1", "yaml": "A: 1", "toml": "A = 1", "json": `{"A": 1}`} {
		if d, err := Parse(format, text); err != nil || d.Root.Get("A").Text != "1" {
			t.Errorf("%s: %v", format, err)
		}
		if d, err := Parse(format, ""); format != "json" && (err != nil || d.Root.Kind != tree.Map) {
			t.Errorf("empty %s: %v", format, err)
		}
	}
	if _, err := Parse("", "x"); err == nil {
		t.Error("read a file of no format")
	}
}
