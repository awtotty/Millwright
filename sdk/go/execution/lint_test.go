package execution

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

func TestLintWarnsWhenCapabilityNotDeclaredInRequires(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-blueprint-requires"},
		"spec": map[string]interface{}{
			"requires": map[string]interface{}{"capabilities": []interface{}{"github.pr.list"}},
			"workflow": []interface{}{
				map[string]interface{}{"id": "r", "uses": "agent.review", "with": map[string]interface{}{}},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range result.Warnings {
		if w.Code == "CAPABILITY_NOT_DECLARED_IN_REQUIRES" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected CAPABILITY_NOT_DECLARED_IN_REQUIRES warning")
	}
}

func TestLintWarnsOnUngatedWriteStep(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-blueprint-write-gate"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{"id": "post", "uses": "github.pr.review.create", "with": map[string]interface{}{}},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range result.Warnings {
		if w.Code == "WRITE_STEP_NOT_GATED" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected WRITE_STEP_NOT_GATED warning")
	}
}

func TestLintWarnsOnMissingStepContract(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-step-contract"},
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
	found := false
	for _, w := range result.Warnings {
		if w.Code == "MISSING_STEP_CONTRACT" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected MISSING_STEP_CONTRACT warning")
	}
}

func TestLintWarnsOnStepOutputReferenceWithoutContract(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-step-output-ref"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{"id": "produce", "uses": "agent.review", "with": map[string]interface{}{}},
				map[string]interface{}{"id": "consume", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo ${steps.produce.outputs.summary}"}},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range result.Warnings {
		if w.Code == "STEP_OUTPUT_REFERENCE_WITHOUT_CONTRACT" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected STEP_OUTPUT_REFERENCE_WITHOUT_CONTRACT warning")
	}
}

func TestLintWarnsOnLoopConditionStepsReference(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-loop-steps-ref"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{
					"id": "loop",
					"while": "${steps.review.outputs.summary == 'FAIL'}",
					"max_iterations": 2,
					"do": []interface{}{map[string]interface{}{"id": "review", "uses": "agent.review", "with": map[string]interface{}{}}},
				},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range result.Warnings {
		if w.Code == "LOOP_CONDITION_USES_STEPS_REF" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected LOOP_CONDITION_USES_STEPS_REF warning")
	}
}

func TestLintWarnsOnLoopChildStepsReference(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-loop-child-steps-ref"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{
					"id": "loop",
					"while": "${loop.iteration < 2}",
					"max_iterations": 2,
					"do": []interface{}{
						map[string]interface{}{"id": "a", "uses": "agent.code", "with": map[string]interface{}{}},
						map[string]interface{}{"id": "b", "uses": "agent.review", "with": map[string]interface{}{"context": "${steps.a.outputs.summary}"}},
					},
				},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range result.Warnings {
		if w.Code == "LOOP_CHILD_USES_STEPS_REF" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected LOOP_CHILD_USES_STEPS_REF warning")
	}
}

func TestLintWarnsOnCapabilityOutputContractMismatch(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-capability-mismatch"},
		"spec": map[string]interface{}{
			"requires": map[string]interface{}{"capabilities": []interface{}{"agent.review"}},
			"workflow": []interface{}{
				map[string]interface{}{
					"id":   "r",
					"uses": "agent.review",
					"with": map[string]interface{}{},
					"contract": map[string]interface{}{
						"output": map[string]interface{}{"schema": map[string]interface{}{"type": "object", "required": []interface{}{"summary", "body"}}},
					},
				},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range result.Warnings {
		if w.Code == "CAPABILITY_OUTPUT_CONTRACT_MISMATCH" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected CAPABILITY_OUTPUT_CONTRACT_MISMATCH warning")
	}
}

func TestLintWarnsOnWorktreeWithoutCleanup(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-worktree-cleanup"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{"id": "prepare", "uses": "shell.exec", "with": map[string]interface{}{"command": "git worktree add /tmp/wt main"}},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range result.Warnings {
		if w.Code == "WORKTREE_WITHOUT_CLEANUP" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected WORKTREE_WITHOUT_CLEANUP warning")
	}
}

func TestLintNoWorktreeCleanupWarningWhenRemovePresent(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "lint-worktree-cleanup-ok"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{"id": "prepare", "uses": "shell.exec", "with": map[string]interface{}{"command": "git worktree add /tmp/wt main"}},
				map[string]interface{}{"id": "cleanup", "uses": "shell.exec", "with": map[string]interface{}{"command": "git worktree remove --force /tmp/wt"}},
			},
		},
	})
	result, err := Lint(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range result.Warnings {
		if w.Code == "WORKTREE_WITHOUT_CLEANUP" {
			t.Fatal("did not expect WORKTREE_WITHOUT_CLEANUP warning")
		}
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
