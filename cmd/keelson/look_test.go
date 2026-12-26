package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLook(t *testing.T) {
	try(t, demoDir(t), []use{
		{"check DIR", 1, "6 bad"},
		{"check -env dev DIR", 1, "docks.toy.depth"},
		{"check -env qa DIR", 1, "there are dev, staging, prod"},
		{"check -quiet -format json DIR", 1, `"level": "warn"`},
		{"check -stdin env DIR", 1, "-stdin needs -env"},
		{"check -stdin ini -env dev DIR", 1, "use env, yaml"},
		{"drift DIR", 0, "128MiB"},
		{"drift -all -format markdown DIR", 0, "| tides.region | same |"},
		{"show -env prod DIR", 0, "(hidden)"},
		{"show -env prod -reveal DIR", 0, "nine-anchors"},
		{"show DIR", 1, "there is no environment"},
		{"show -env prod DIR DIR", 1, "name one folder"},
		{"rules", 0, "yaml-trap"},
		{"rules -format xml", 2, "use table"},
	})
}

func TestStrict(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"keelson.yaml": "environments: {dev: a.env}\nkeys: {A: int}\n", "a.env": "A=1\nB=2\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	try(t, dir, []use{
		{"check DIR", 0, "unknown-key"},
		{"check -strict DIR", 1, "unknown-key"},
		{"check DIR/keelson.yaml", 0, "1 warning"},
	})
}

func TestPiped(t *testing.T) {
	dir := demoDir(t)
	in := filepath.Join(t.TempDir(), "in")
	if err := os.WriteFile(in, []byte("SEED_DATA=maybe\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	old := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = old }()
	try(t, dir, []use{{"check -env dev -stdin env DIR", 1, "maybe: it is not true or false"}})
}
