package infer

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/schema"
)

func write(envs []schema.Env) string {
	var out []string
	for _, e := range envs {
		s := e.Name + "=" + strings.Join(e.Files, ",")
		if e.Live {
			s += "!"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func TestNamed(t *testing.T) {
	envs, err := Named([]string{"a=x.yaml,y.env", "prod=z.toml"})
	if got := write(envs); err != nil || got != "a=x.yaml,y.env prod=z.toml!" {
		t.Error(got, err)
	}
	if _, err := Named([]string{"a"}); err == nil {
		t.Error("took a name without files")
	}
}
