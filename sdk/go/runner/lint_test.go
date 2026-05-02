package runner

import (
	"path/filepath"
	"testing"
)

func TestLintWarnsOnExternalStepWithoutRetry(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-blueprint"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{"id": "r", "uses": "agent.review", "with": map[string]interface{}{}},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Warnings) == 0 {
		t.Fatal("expected lint warnings")
	}
}

func TestLintWarnsOnNonReadOnlyLocalFactory(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Blueprint", "metadata": map[string]interface{}{"name": "b"},
		"spec": map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "s", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo hi"}}}},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "f"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "local"},
			"providers": map[string]interface{}{"shell.exec": map[string]interface{}{"provider": "local-shell"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := Lint(factoryPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Warnings) == 0 {
		t.Fatal("expected lint warnings")
	}
}
