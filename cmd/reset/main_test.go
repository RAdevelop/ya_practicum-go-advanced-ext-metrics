package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPtrPrimitivesAndContainers(t *testing.T) {
	dir := t.TempDir()
	src := `package p

// generate:reset
type S struct {
	PStr  *string
	PBool *bool
	PSl   *[]int
	PMap  *map[string]int
}
`
	if err := os.WriteFile(filepath.Join(dir, "s.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := processPackage(dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, generatedFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`(*s.PStr) = ""`,
		`(*s.PBool) = false`,
		`(*s.PSl) = (*s.PSl)[:0]`,
		`clear((*s.PMap))`,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("generated code missing %q\n%s", want, got)
		}
	}
	// убедиться, что для *string не ищется Reset
	if strings.Contains(string(got), "any(&s.PStr)") {
		t.Errorf("unexpected Reset lookup for *string\n%s", got)
	}
}
