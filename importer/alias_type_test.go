package importer

import (
	"go/types"
	"reflect"
	"testing"
)

// aliasTarget is a host type whose reflect name differs from the name it is
// registered under. Go aliases such as encoding/json.RawMessage behave this
// way on newer toolchains, where reflect reports the aliased target's name.
type aliasTarget []byte

// TestImportTypeRegisteredUnderDifferentName verifies that a host type is
// declared in the package scope under the name it was registered with, not
// under its reflect name.
func TestImportTypeRegisteredUnderDifferentName(t *testing.T) {
	reg := NewRegistry()
	pkg := reg.RegisterPackage("test/aliaspkg", "aliaspkg")
	pkg.AddType("Alias", reflect.TypeOf(aliasTarget(nil)), "")

	typesPkg, err := NewImporter(reg).Import("test/aliaspkg")
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	obj := typesPkg.Scope().Lookup("Alias")
	if obj == nil {
		t.Fatalf("Alias missing from package scope; scope names: %v", typesPkg.Scope().Names())
	}
	tn, ok := obj.(*types.TypeName)
	if !ok {
		t.Fatalf("Alias is %T, want *types.TypeName", obj)
	}
	if !tn.IsAlias() {
		t.Errorf("Alias should be an alias of the host type, not a new named type")
	}
	named, ok := tn.Type().(*types.Named)
	if !ok {
		t.Fatalf("Alias.Type() is %T, want *types.Named", tn.Type())
	}
	if rt, ok := reg.LookupExternalType(named); !ok || rt != reflect.TypeOf(aliasTarget(nil)) {
		t.Errorf("Alias does not map back to the host reflect type: got %v, %v", rt, ok)
	}
	if typesPkg.Scope().Lookup("aliasTarget") != nil {
		t.Errorf("reflect name leaked into package scope")
	}
}

// TestImportTypeRegisteredUnderOwnNameIsUnchanged verifies that the ordinary
// case, where the registered name equals the reflect name, is unaffected.
func TestImportTypeRegisteredUnderOwnNameIsUnchanged(t *testing.T) {
	reg := NewRegistry()
	pkg := reg.RegisterPackage("test/ownnamepkg", "ownnamepkg")
	pkg.AddType("aliasTarget", reflect.TypeOf(aliasTarget(nil)), "")

	typesPkg, err := NewImporter(reg).Import("test/ownnamepkg")
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if typesPkg.Scope().Lookup("aliasTarget") == nil {
		t.Fatalf("aliasTarget missing from package scope; scope names: %v", typesPkg.Scope().Names())
	}
}
