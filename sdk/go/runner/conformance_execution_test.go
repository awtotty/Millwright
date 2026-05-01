package runner

import (
	"path/filepath"
	"testing"
)

func TestExecutionConformance_ForEachSequential(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "conformance-exec-foreach"},
		"spec": map[string]interface{}{
			"input": map[string]interface{}{"schema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{"items": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}}},
				"required":   []interface{}{"items"},
			}},
			"workflow": []interface{}{
				map[string]interface{}{
					"id":       "loop",
					"for_each": "${input.items}",
					"as":       "item",
					"do": []interface{}{
						map[string]interface{}{"id": "echo", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo ${item}"}},
					},
				},
			},
		},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), InputJSON: `{"items":["one","two","three"]}`, Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	steps := run["status"].(map[string]interface{})["steps"].(map[string]interface{})
	if _, ok := steps["loop_0_echo"]; !ok {
		t.Fatalf("missing loop_0_echo")
	}
	if _, ok := steps["loop_1_echo"]; !ok {
		t.Fatalf("missing loop_1_echo")
	}
	if _, ok := steps["loop_2_echo"]; !ok {
		t.Fatalf("missing loop_2_echo")
	}
}

func TestExecutionConformance_ReadOnlyViolationCode(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "conformance-readonly"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{"id": "write", "uses": "github.pr.review.create", "with": map[string]interface{}{}},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Factory",
		"metadata":   map[string]interface{}{"name": "conformance-readonly-factory"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "local"},
			"providers": map[string]interface{}{"github.pr.review.create": map[string]interface{}{"provider": "local-shell"}},
			"policy":    map[string]interface{}{"read_only": true},
		},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected read-only policy violation")
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	errObj := status["error"].(map[string]interface{})
	if got := errObj["code"]; got != "STEP_FAILED" {
		t.Fatalf("expected run error code STEP_FAILED, got %#v", got)
	}
	steps := status["steps"].(map[string]interface{})
	step := steps["write"].(map[string]interface{})
	stepErr := step["error"].(map[string]interface{})
	if got := stepErr["code"]; got != "READ_ONLY_POLICY_VIOLATION" {
		t.Fatalf("expected step error code READ_ONLY_POLICY_VIOLATION, got %#v", got)
	}
}
