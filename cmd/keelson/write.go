package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/betulaydurmuss/keelson/internal/demo"
)

func init() {
	register(command{"demo", "write a made-up project to try things on", demoCmd})
}

func demoCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("demo", stderr, "")
	dir := fs.String("dir", "", "new folder for the project")
	if err := fs.read(args); err != nil {
		return err
	}
	if *dir == "" {
		return errors.New("name a new folder with -dir")
	}
	if err := demo.Write(*dir); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stdout, "wrote a made-up project to %s\ntry: keelson check %s\n", *dir, *dir)
	return err
}
