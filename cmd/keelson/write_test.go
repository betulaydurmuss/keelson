package main

import (
	"testing"
)

func TestWrite(t *testing.T) {
	try(t, demoDir(t), []use{
		{"demo", 1, "-dir"},
		{"demo -dir DIR", 1, "not empty"},
	})
}
