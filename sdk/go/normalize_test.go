package millwright

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeBlueprintDefaultsEmptyInputAndOutput(t *testing.T) {
	artifact := map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata": map[string]interface{}{
			"name": "empty-defaults",
		},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{
					"id":   "cleanup",
					"uses": "shell.exec",
				},
			},
		},
	}

	NormalizeArtifact(artifact)
	spec := artifact["spec"].(map[string]interface{})

	input, ok := spec["input"].(map[string]interface{})
	if !ok {
		t.Fatal("expected spec.input default")
	}
	assertEmptyObjectSchema(t, input["schema"])

	output, ok := spec["output"].(map[string]interface{})
	if !ok {
		t.Fatal("expected spec.output default")
	}
	assertEmptyObjectSchema(t, output["schema"])
	values, ok := output["values"].(map[string]interface{})
	if !ok {
		t.Fatal("expected spec.output.values default")
	}
	if len(values) != 0 {
		t.Fatalf("expected empty output values, got %#v", values)
	}

	if err := ValidateArtifact(artifact); err != nil {
		t.Fatalf("expected normalized artifact to validate: %v", err)
	}
}

func TestNormalizeCheck(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "blueprint.mw.json")
	artifact := map[string]interface{}{
		"$schema":    "https://millwright.run/schemas/v0.1/blueprint.schema.json",
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata": map[string]interface{}{
			"name": "check-normalized",
		},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{
					"id":   "test",
					"uses": "shell.exec",
				},
			},
		},
	}
	NormalizeArtifact(artifact)
	data, err := MarshalCanonical(artifact)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	if err := NormalizeCommandWithOptions(path, NormalizeOptions{Check: true}); err != nil {
		t.Fatalf("expected normalized check to pass: %v", err)
	}

	if err := os.WriteFile(path, []byte(`{"millwright": "0.1","kind":"Blueprint","metadata":{"name":"check-normalized"},"spec":{"workflow":[{"id":"test","uses":"shell.exec"}]}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := NormalizeCommandWithOptions(path, NormalizeOptions{Check: true, JSON: true}); !errors.Is(err, errNormalizeCheckFailed) {
		t.Fatalf("expected normalize check failure, got %v", err)
	}
}

func TestNormalizeWrite(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "blueprint.mw.json")
	compact := []byte(`{"millwright": "0.1","kind":"Blueprint","metadata":{"name":"write-normalized"},"spec":{"workflow":[{"id":"test","uses":"shell.exec"}]}}`)
	if err := os.WriteFile(jsonPath, compact, 0644); err != nil {
		t.Fatal(err)
	}
	if err := NormalizeCommandWithOptions(jsonPath, NormalizeOptions{Write: true}); err != nil {
		t.Fatalf("expected write normalize to pass: %v", err)
	}
	artifact, err := LoadArtifact(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateArtifact(artifact); err != nil {
		t.Fatalf("expected written artifact to validate: %v", err)
	}
	if err := NormalizeCommandWithOptions(jsonPath, NormalizeOptions{Check: true}); err != nil {
		t.Fatalf("expected written artifact to be normalized: %v", err)
	}

	yamlPath := filepath.Join(dir, "blueprint.mw.yaml")
	if err := os.WriteFile(yamlPath, []byte("millwright: '0.1'\nkind: Blueprint\nmetadata:\n  name: yaml\nspec:\n  workflow:\n    - id: test\n      uses: shell.exec\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := NormalizeCommandWithOptions(yamlPath, NormalizeOptions{Write: true}); err == nil {
		t.Fatal("expected --write to reject YAML projections")
	}
}

func assertEmptyObjectSchema(t *testing.T, value interface{}) {
	t.Helper()
	schema, ok := value.(map[string]interface{})
	if !ok {
		t.Fatalf("expected schema object, got %#v", value)
	}
	if schema["type"] != "object" {
		t.Fatalf("expected object schema, got %#v", schema["type"])
	}
	additional, ok := schema["additionalProperties"].(bool)
	if !ok || !additional {
		t.Fatalf("expected additionalProperties true, got %#v", schema["additionalProperties"])
	}
	properties, ok := schema["properties"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected properties object, got %#v", schema["properties"])
	}
	if len(properties) != 0 {
		t.Fatalf("expected empty properties, got %#v", properties)
	}
}
