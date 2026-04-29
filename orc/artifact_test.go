package orc

import "testing"

func TestLoadYAMLProjection(t *testing.T) {
	path, err := FindRepoFile("examples/issue-to-pr.orc.yaml")
	if err != nil {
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
