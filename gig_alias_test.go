package gig

import (
	"reflect"
	"testing"

	"github.com/t04dJ14n9/gig/importer"
)

// gigAliasBytes is a host type registered under a different name, mirroring
// encoding/json.RawMessage on toolchains where it is an alias.
type gigAliasBytes []byte

// TestBuild_ImportsTypeRegisteredUnderDifferentName verifies that interpreted
// code can name and use a host type by its registered name even when the
// host type's reflect name differs.
func TestBuild_ImportsTypeRegisteredUnderDifferentName(t *testing.T) {
	reg := importer.NewRegistry()
	pkg := reg.RegisterPackage("test/gigaliaspkg", "gigaliaspkg")
	pkg.AddType("Alias", reflect.TypeOf(gigAliasBytes(nil)), "")

	source := `
package main

import "test/gigaliaspkg"

func Size() int {
	var b gigaliaspkg.Alias = []byte("abc")
	return len(b)
}
`
	prog, err := Build(source, WithRegistry(reg))
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	got, err := prog.Run("Size")
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if n, ok := got.(int); !ok || n != 3 {
		t.Errorf("Size() = %v (%T), want 3", got, got)
	}
}
