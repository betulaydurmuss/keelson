package drift

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/project"
)

func build(t *testing.T, keys, a, b string) []Row {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"keelson.yaml": "environments: {a: a.yaml, b: b.yaml}\n" + keys, "a.yaml": a, "b.yaml": b} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return Build(s, check.Run(s))
}

func write(rows []Row) string {
	var out []string
	for _, r := range rows {
		s := r.Path + " " + r.State
		for _, c := range r.Cells {
			s += " " + c.State + ":" + c.Text + c.Mark
		}
		out = append(out, s)
	}
	return strings.Join(out, "\n")
}

func TestStates(t *testing.T) {
	got := write(build(t, "keys: {c: {default: x}, e: {only: a}, f: string, a: string}", "z: 1\na: v\nb: {x: 1}\nc: y\nl: [1, 2]", "a: v\nb: {x: 2}\nl: [1, 2]\ne: 5"))
	want := "c differs set:y default:x\ne gap unset: set:5\nf gap unset: unset:\na same set:v set:v\nz gap set:1 unset:\nb.x differs set:1 set:2\nl same set:[1, 2] set:[1, 2]"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestMarks(t *testing.T) {
	got := write(build(t, "keys: {url: url}", "token: one\nurl: 'http://u:a@h/'\nsecret: x", "token: two\nurl: 'http://u:b@h/'\nsecret: x"))
	want := "url differs set:http://u:(hidden)@h/A set:http://u:(hidden)@h/B\ntoken differs set:(hidden)A set:(hidden)B\nsecret same set:(hidden)A set:(hidden)A"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if letters(0)+letters(25)+letters(26)+letters(53) != "AZAABB" {
		t.Error("letters")
	}
}

func TestLevels(t *testing.T) {
	if r := build(t, "keys: {p: {same: true}}", "p: x", "p: y")[0]; r.Cells[0].Level != "" || r.Cells[1].Level != check.Bad {
		t.Errorf("a finding about several environments: %+v", r)
	}
	r := build(t, "keys: {p: port}", "p: 0", "p: 80")[0]
	if r.Level != check.Bad || r.Cells[0].Level != check.Bad || r.Cells[1].Level != "" || r.Type != "port" || r.Cells[0].Group != 1 || r.Cells[1].Group != 2 {
		t.Errorf("%+v", r)
	}
}
