package execution

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTestBundleNoScenarios(t *testing.T) {
	dir := t.TempDir()
	if err := writeJSONFile(filepath.Join(dir, "blueprint.mw.json"), map[string]interface{}{
		"millwright": "0.1", "kind": "Blueprint", "metadata": map[string]interface{}{"name": "b"},
		"spec": map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "s", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo hi"}}}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(dir, "factory.mw.json"), map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "f"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "temporal", "address": "localhost:7233", "namespace": "default", "task_queue": "t"},
			"providers": map[string]interface{}{"shell.exec": map[string]interface{}{"provider": "local-shell"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := TestBundle(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Checks) == 0 {
		t.Fatal("expected checks")
	}
}

func TestTestBundleExecutesScenarioExpectSuccess(t *testing.T) {
	dir := t.TempDir()
	if err := writeJSONFile(filepath.Join(dir, "blueprint.mw.json"), map[string]interface{}{
		"millwright": "0.1", "kind": "Blueprint", "metadata": map[string]interface{}{"name": "b"},
		"spec": map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "s", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo hi"}}}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(dir, "factory.mw.json"), map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "f"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "temporal", "address": "localhost:7233", "namespace": "default", "task_queue": "t"},
			"providers": map[string]interface{}{"shell.exec": map[string]interface{}{"provider": "local-shell"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	testsDir := filepath.Join(dir, "tests")
	if err := os.MkdirAll(testsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(testsDir, "ok.json"), map[string]interface{}{"name": "ok", "expect_success": true, "expected_step_phases": map[string]interface{}{"s": "succeeded"}, "step_outputs": map[string]interface{}{"s": map[string]interface{}{"stdout": "hi", "exit_code": 0}}}); err != nil {
		t.Fatal(err)
	}
	result, err := TestBundle(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Scenarios) != 1 || !result.Scenarios[0].Valid {
		t.Fatal("expected valid executed scenario")
	}
}

func TestTestBundleExecutesScenarioExpectFailure(t *testing.T) {
	dir := t.TempDir()
	if err := writeJSONFile(filepath.Join(dir, "blueprint.mw.json"), map[string]interface{}{
		"millwright": "0.1", "kind": "Blueprint", "metadata": map[string]interface{}{"name": "b"},
		"spec": map[string]interface{}{
			"input": map[string]interface{}{"schema": map[string]interface{}{"type": "object", "required": []interface{}{"name"}, "properties": map[string]interface{}{"name": map[string]interface{}{"type": "string"}}}},
			"workflow": []interface{}{map[string]interface{}{"id": "s", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo hi"}}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(dir, "factory.mw.json"), map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "f"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "temporal", "address": "localhost:7233", "namespace": "default", "task_queue": "t"},
			"providers": map[string]interface{}{"shell.exec": map[string]interface{}{"provider": "local-shell"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	testsDir := filepath.Join(dir, "tests")
	if err := os.MkdirAll(testsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(testsDir, "fail.json"), map[string]interface{}{"name": "fail", "expect_success": false, "expected_run_error_code": "INPUT_VALIDATION_FAILED"}); err != nil {
		t.Fatal(err)
	}
	result, err := TestBundle(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Scenarios) != 1 || !result.Scenarios[0].Valid {
		t.Fatal("expected valid scenario expecting failure")
	}
}

func TestTestBundleInvalidScenario(t *testing.T) {
	dir := t.TempDir()
	if err := writeJSONFile(filepath.Join(dir, "blueprint.mw.json"), map[string]interface{}{
		"millwright": "0.1", "kind": "Blueprint", "metadata": map[string]interface{}{"name": "b"},
		"spec": map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "s", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo hi"}}}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(dir, "factory.mw.json"), map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "f"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "temporal", "address": "localhost:7233", "namespace": "default", "task_queue": "t"},
			"providers": map[string]interface{}{"shell.exec": map[string]interface{}{"provider": "local-shell"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	testsDir := filepath.Join(dir, "tests")
	if err := os.MkdirAll(testsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(testsDir, "bad.json"), map[string]interface{}{"input": map[string]interface{}{"x": 1}}); err != nil {
		t.Fatal(err)
	}
	result, err := TestBundle(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Scenarios) != 1 || result.Scenarios[0].Valid {
		t.Fatal("expected invalid scenario")
	}
}
