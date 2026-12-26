package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInit(t *testing.T) {
	dir := t.TempDir()
	try(t, dir, []use{{"init -dir DIR", 1, "no files are named after"}})
	for name, text := range map[string]string{".env.dev": "PORT=80\n", ".env.prod": "PORT=443\n", "bad.env": "PORT\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	try(t, dir, []use{
		{"init -print -dir DIR", 0, "PORT: {type: port, required: true}"},
		{"init -dir DIR a=gone.env", 1, "there is no file gone.env"},
		{"init -dir DIR a=bad.env", 1, "bad.env: line 1"},
		{"init -dir DIR a", 1, "name=file"},
		{"init -dir DIR", 0, "wrote"},
		{"init -dir DIR", 1, "is there already"},
		{"check -strict DIR", 0, "0 bad"},
	})
}

func TestWrite(t *testing.T) {
	try(t, demoDir(t), []use{
		{"example DIR", 0, "# Fill the harbour with made-up ships\n# bool, only in dev, staging\nSEED_DATA="},
		{"example DIR", 0, "left out"},
		{"example -as yaml -env prod DIR", 0, "server:\n  # Where the service listens\n"},
		{"example -as ini DIR", 1, "use env or yaml"},
		{"example -env qa DIR", 1, "there is no environment"},
		{"docs DIR", 0, "| `cache.size` | size, at most 2GiB | `64MiB` |"},
		{"demo", 1, "-dir"},
		{"demo -dir DIR", 1, "not empty"},
	})
}
