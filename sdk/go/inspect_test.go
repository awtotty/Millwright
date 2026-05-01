package millwright

import "testing"

func TestInspectBlueprint(t *testing.T) {
	path, err := FindRepoFile("examples/hello-output/hello-output.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := LoadArtifact(path)
	if err != nil {
		t.Fatal(err)
	}
	artifact = NormalizeArtifact(artifact)
	result, err := InspectArtifact(artifact)
	if err != nil {
		t.Fatal(err)
	}
	if result.Kind != "Blueprint" || result.Name != "hello-output" {
		t.Fatalf("unexpected inspect result: %#v", result)
	}
	if len(result.Capabilities) != 1 || result.Capabilities[0] != "shell.exec" {
		t.Fatalf("unexpected capabilities: %#v", result.Capabilities)
	}
	if len(result.Steps) != 1 || result.Steps[0].ID != "hello" || result.Steps[0].Uses != "shell.exec" {
		t.Fatalf("unexpected steps: %#v", result.Steps)
	}
	if result.OutputEmpty {
		t.Fatal("expected non-empty output")
	}
}

func TestInspectFactory(t *testing.T) {
	path, err := FindRepoFile("examples/hello-shell/hello-shell.factory.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := LoadArtifact(path)
	if err != nil {
		t.Fatal(err)
	}
	result, err := InspectArtifact(artifact)
	if err != nil {
		t.Fatal(err)
	}
	if result.Kind != "Factory" || result.Name != "hello-shell-local" {
		t.Fatalf("unexpected inspect result: %#v", result)
	}
	if result.Blueprint["ref"] != "./hello-shell.mw.json" {
		t.Fatalf("unexpected blueprint ref: %#v", result.Blueprint)
	}
	if result.Providers["shell.exec"] != "local-shell" {
		t.Fatalf("unexpected providers: %#v", result.Providers)
	}
	if len(result.Triggers) != 1 || result.Triggers[0] != "manual" {
		t.Fatalf("unexpected triggers: %#v", result.Triggers)
	}
}
