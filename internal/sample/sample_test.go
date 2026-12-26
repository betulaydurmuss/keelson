package sample

import (
	"testing"

	"github.com/betulaydurmuss/keelson/internal/dotenv"
	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/yaml"
)

func read(t *testing.T, keys string) *schema.Schema {
	t.Helper()
	d, err := yaml.Parse("environments: {dev: x, prod: y}\nkeys:\n" + keys)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.Read(d)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const keys = `
  PORT: {type: port, default: 8080, description: where it listens}
  API_TOKEN: {required: true, default: hush}
  NOTE: {example: 'say "$hi" #1', only: prod}
  OLD: {deprecated: use NOTE}
  log.level: {values: [debug, info]}
  log.no: {type: list}
  "x|y.*": int
`

func TestEnv(t *testing.T) {
	got, left := Env(read(t, keys), "")
	want := "# where it listens\n# port\nPORT=8080\n\n# string, secret\nAPI_TOKEN=\n\n# string, only in prod\nNOTE=\"say \\\"\\$hi\\\" #1\"\n"
	if got != want || left != 2 {
		t.Errorf("%d left out\n%s", left, got)
	}
	d, err := dotenv.Parse(got)
	if err != nil || d.Root.Get("NOTE").Text != `say "$hi" #1` {
		t.Error("it does not read back", err)
	}
	if got, _ := Env(read(t, keys), "dev"); len(got) >= len(want) {
		t.Error("a setting of another environment")
	}
}

func TestYAML(t *testing.T) {
	got, err := YAML(read(t, keys), "dev")
	want := "# where it listens\n# port\nPORT: 8080\n# string, secret\nAPI_TOKEN:\nlog:\n  # string, one of debug, info\n  level: \"debug\"\n  # list\n  \"no\": []\n"
	if err != nil || got != want {
		t.Errorf("%v\n%s", err, got)
	}
	if _, err := YAML(read(t, "  a: int\n  a.b: int\n"), ""); err == nil {
		t.Error("a is a value and a map")
	}
	if _, err := YAML(read(t, "  'a.*': int\n"), ""); err == nil {
		t.Error("nothing to write")
	}
}

func TestMarkdown(t *testing.T) {
	want := "| Setting | Takes | Default | What it is for |\n| --- | --- | --- | --- |\n| `A` | int, at least 1, at most 5 | `2` | how \\*many\\* |\n| `B_KEY` | string |  | Deprecated: use C\\_D |\n"
	if got := Markdown(read(t, "  A: {type: int, min: 1, max: 5, default: 2, description: how *many*}\n  B_KEY: {deprecated: use C_D}\n")); got != want {
		t.Errorf("%s", got)
	}
}
