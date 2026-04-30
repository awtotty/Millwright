package millwright

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadYAMLProjection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "blueprint.mw.yaml")
	if err := os.WriteFile(path, []byte("millwright: '0.1'\nkind: Blueprint\nmetadata:\n  name: yaml-projection\nspec:\n  workflow:\n    - id: hello\n      uses: shell.exec\n"), 0644); err != nil {
		t.Fatal(err)
	}
	artifact, err := LoadArtifact(path)
	if err != nil {
		t.Fatal(err)
	}
	kind, err := Kind(artifact)
	if err != nil {
		t.Fatal(err)
	}
	if kind != "Blueprint" {
		t.Fatalf("expected Blueprint, got %q", kind)
	}
}

func TestMarshalCanonicalProducesJSON(t *testing.T) {
	data, err := MarshalCanonical(map[string]interface{}{"kind": "Blueprint"})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"kind\": \"Blueprint\"\n}"
	if string(data) != want {
		t.Fatalf("unexpected canonical JSON:\n%s", string(data))
	}
}
