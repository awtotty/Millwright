package execution

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

func TestCreateRunEmptyInputBlueprint(t *testing.T) {
	blueprintPath, err := millwright.FindRepoFile("examples/hello-shell/blueprint.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	runsRoot := filepath.Join(t.TempDir(), ".mw", "runs")
	result, err := CreateRun(blueprintPath, RunOptions{
		RunsRoot: runsRoot,
		Now:      fixedRunTime(),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileExists(t, filepath.Join(result.RunDir, "invocation.json"))
	assertFileExists(t, filepath.Join(result.RunDir, "run.json"))
	assertFileExists(t, filepath.Join(result.RunDir, "output.json"))
	assertFileExists(t, filepath.Join(result.RunDir, "events.jsonl"))

	run := loadTestArtifact(t, filepath.Join(result.RunDir, "run.json"))
	if err := millwright.ValidateArtifact(run); err != nil {
		t.Fatalf("generated run should validate: %v", err)
	}
	if got := run["kind"]; got != "Run" {
		t.Fatalf("expected Run kind, got %#v", got)
	}
	status := run["status"].(map[string]interface{})
	if got := status["phase"]; got != "succeeded" {
		t.Fatalf("expected succeeded phase, got %#v", got)
	}
	input := run["spec"].(map[string]interface{})["invocation"].(map[string]interface{})["input"].(map[string]interface{})
	if len(input) != 0 {
		t.Fatalf("expected empty input, got %#v", input)
	}
}

func TestCreateRunRequiredInput(t *testing.T) {
	blueprintPath := writeRequiredInputBlueprint(t)
	result, err := CreateRun(blueprintPath, RunOptions{
		RunsRoot:  filepath.Join(t.TempDir(), ".mw", "runs"),
		InputJSON: `{"issue_url":"https://github.com/acme/web/issues/42"}`,
		Now:       fixedRunTime(),
		NoExecute: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	run := loadTestArtifact(t, result.RunPath)
	input := run["spec"].(map[string]interface{})["invocation"].(map[string]interface{})["input"].(map[string]interface{})
	if got := input["issue_url"]; got != "https://github.com/acme/web/issues/42" {
		t.Fatalf("unexpected issue_url: %#v", got)
	}
	if err := millwright.ValidateArtifact(run); err != nil {
		t.Fatalf("generated run should validate: %v", err)
	}
}

func TestCreateRunNoExecuteLeavesRunPending(t *testing.T) {
	blueprintPath, err := millwright.FindRepoFile("examples/hello-shell/blueprint.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(blueprintPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime(), NoExecute: true})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	if got := status["phase"]; got != "pending" {
		t.Fatalf("expected pending phase, got %#v", got)
	}
}

func TestCreateRunShellExecSuccess(t *testing.T) {
	blueprintPath, err := millwright.FindRepoFile("examples/hello-shell/blueprint.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(blueprintPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	if got := status["phase"]; got != "succeeded" {
		t.Fatalf("expected succeeded phase, got %#v", got)
	}
	logs, err := os.ReadFile(filepath.Join(result.RunDir, "steps", "hello", "logs.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(logs) != "hello\n" {
		t.Fatalf("unexpected logs: %q", string(logs))
	}
}

func TestCreateRunInterpolatesInput(t *testing.T) {
	blueprintPath, err := millwright.FindRepoFile("examples/hello-input/blueprint.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(blueprintPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), InputJSON: `{"name":"millwright"}`, Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	logs, err := os.ReadFile(filepath.Join(result.RunDir, "steps", "hello", "logs.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(logs) != "hello millwright\n" {
		t.Fatalf("unexpected logs: %q", string(logs))
	}
}

func TestCreateRunInterpolatesStepOutputs(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "step-output-interpolation"},
		"spec": map[string]interface{}{"workflow": []interface{}{
			map[string]interface{}{"id": "first", "uses": "shell.exec", "with": map[string]interface{}{"command": "printf hello"}},
			map[string]interface{}{"id": "second", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo ${steps.first.outputs.stdout} world"}},
		}},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	logs, err := os.ReadFile(filepath.Join(result.RunDir, "steps", "second", "logs.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(logs) != "hello world\n" {
		t.Fatalf("unexpected logs: %q", string(logs))
	}
}

func TestCreateRunMissingInterpolationFails(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "missing-expression"},
		"spec":       map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "hello", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo ${input.missing}"}}}},
	})
	_, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected missing expression to fail")
	}
}

func TestCreateRunMaterializesOutput(t *testing.T) {
	blueprintPath, err := millwright.FindRepoFile("examples/hello-output/blueprint.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(blueprintPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	output := run["status"].(map[string]interface{})["output"].(map[string]interface{})
	if got := output["message"]; got != "hello" {
		t.Fatalf("expected output message hello, got %#v", got)
	}
	outputFile := loadTestArtifact(t, filepath.Join(result.RunDir, "output.json"))
	if got := outputFile["message"]; got != "hello" {
		t.Fatalf("expected output.json message hello, got %#v", got)
	}
}

func TestCreateRunStepOutputContractValidationFailure(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "bad-step-output-contract"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{
					"id":   "hello",
					"uses": "shell.exec",
					"with": map[string]interface{}{"command": "printf hello"},
					"contract": map[string]interface{}{
						"output": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"required": []interface{}{"url"},
								"properties": map[string]interface{}{"url": map[string]interface{}{"type": "string"}},
							},
						},
					},
				},
			},
		},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected step output contract validation failure")
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	if got := status["phase"]; got != "failed" {
		t.Fatalf("expected failed phase, got %#v", got)
	}
	steps := status["steps"].(map[string]interface{})
	hello := steps["hello"].(map[string]interface{})
	errObj := hello["error"].(map[string]interface{})
	if got := errObj["code"]; got != "STEP_OUTPUT_CONTRACT_VIOLATION" {
		t.Fatalf("expected STEP_OUTPUT_CONTRACT_VIOLATION, got %#v", got)
	}
}

func TestCreateRunStepInputContractValidationFailure(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "bad-step-input-contract"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{
					"id":   "hello",
					"uses": "shell.exec",
					"with": map[string]interface{}{"command": "printf hello"},
					"contract": map[string]interface{}{
						"input": map[string]interface{}{
							"schema": map[string]interface{}{
								"type": "object",
								"required": []interface{}{"missing"},
								"properties": map[string]interface{}{"missing": map[string]interface{}{"type": "string"}},
							},
						},
					},
				},
			},
		},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected step input contract validation failure")
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	steps := status["steps"].(map[string]interface{})
	hello := steps["hello"].(map[string]interface{})
	errObj := hello["error"].(map[string]interface{})
	if got := errObj["code"]; got != "STEP_INPUT_CONTRACT_VIOLATION" {
		t.Fatalf("expected STEP_INPUT_CONTRACT_VIOLATION, got %#v", got)
	}
}

func TestCreateRunOutputValidationFailure(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "bad-output"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{map[string]interface{}{"id": "hello", "uses": "shell.exec", "with": map[string]interface{}{"command": "printf hello"}}},
			"output": map[string]interface{}{
				"schema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{"count": map[string]interface{}{"type": "integer"}}, "required": []interface{}{"count"}},
				"values": map[string]interface{}{"count": "${steps.hello.outputs.stdout}"},
			},
		},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected output validation failure")
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	if got := status["phase"]; got != "failed" {
		t.Fatalf("expected failed phase, got %#v", got)
	}
	runErr := status["error"].(map[string]interface{})
	if got := runErr["code"]; got != "OUTPUT_MATERIALIZATION_FAILED" {
		t.Fatalf("expected OUTPUT_MATERIALIZATION_FAILED, got %#v", got)
	}
}

func TestCreateRunOmittedOutputDefaultsToEmpty(t *testing.T) {
	blueprintPath, err := millwright.FindRepoFile("examples/hello-shell/blueprint.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(blueprintPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	output := run["status"].(map[string]interface{})["output"].(map[string]interface{})
	if len(output) != 0 {
		t.Fatalf("expected empty output, got %#v", output)
	}
}

func TestCreateRunExecutesDependencyOrder(t *testing.T) {
	blueprintPath := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "dependencies"},
		"spec": map[string]interface{}{"workflow": []interface{}{
			map[string]interface{}{"id": "first", "uses": "shell.exec", "with": map[string]interface{}{"command": "printf first"}},
			map[string]interface{}{"id": "second", "needs": []interface{}{"first"}, "uses": "shell.exec", "with": map[string]interface{}{"command": "printf second"}},
			map[string]interface{}{"id": "third", "needs": []interface{}{"second"}, "uses": "shell.exec", "with": map[string]interface{}{"command": "printf third"}},
		}},
	})
	result, err := CreateRun(blueprintPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	events, err := os.ReadFile(filepath.Join(result.RunDir, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	eventText := string(events)
	first := strings.Index(eventText, `"step_id":"first"`)
	second := strings.Index(eventText, `"step_id":"second"`)
	third := strings.Index(eventText, `"step_id":"third"`)
	if first < 0 || second < 0 || third < 0 {
		t.Fatalf("missing step events: %s", eventText)
	}
	if !(first < second && second < third) {
		t.Fatalf("expected first before second before third, events: %s", eventText)
	}
}

func TestCreateRunForEachExpandsAndRuns(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "foreach"},
		"spec": map[string]interface{}{
			"input": map[string]interface{}{"schema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{"items": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}}}, "required": []interface{}{"items"}}},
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
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), InputJSON: `{"items":["a","b"]}`, Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	steps := run["status"].(map[string]interface{})["steps"].(map[string]interface{})
	if _, ok := steps["loop_0_echo"]; !ok {
		t.Fatalf("expected expanded step loop_0_echo, got %#v", steps)
	}
	if _, ok := steps["loop_1_echo"]; !ok {
		t.Fatalf("expected expanded step loop_1_echo, got %#v", steps)
	}
}

func TestCreateRunRetryMaxAttempts(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "retry"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{"id": "retry", "uses": "shell.exec", "retry": map[string]interface{}{"max_attempts": 2}, "with": map[string]interface{}{"command": "if [ ! -f $MW_STEP_DIR/.ok ]; then touch $MW_STEP_DIR/.ok; echo fail >&2; exit 1; fi; echo ok"}},
			},
		},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	if status["phase"] != "succeeded" {
		t.Fatalf("expected succeeded, got %#v", status["phase"])
	}
}

func TestCreateRunReadOnlyPolicyBlocksWriteCapability(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "readonly"},
		"spec":       map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "write", "uses": "github.pr.review.create", "with": map[string]interface{}{}}}},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Factory",
		"metadata":   map[string]interface{}{"name": "readonly-factory"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "local"},
			"providers": map[string]interface{}{"github.pr.review.create": map[string]interface{}{"provider": "local-shell"}},
			"policy":    map[string]interface{}{"read_only": true},
		},
	}); err != nil {
		t.Fatal(err)
	}
	_, err := CreateRun(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil || !strings.Contains(err.Error(), "read_only=true") {
		t.Fatalf("expected read-only violation, got %v", err)
	}
}

func TestCreateRunSkipsFalseCondition(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "conditional-skip"},
		"spec": map[string]interface{}{
			"input": map[string]interface{}{"schema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{"run_step": map[string]interface{}{"type": "boolean"}},
				"required":   []interface{}{"run_step"},
			}},
			"workflow": []interface{}{
				map[string]interface{}{"id": "skip", "if": "${input.run_step == true}", "uses": "shell.exec", "with": map[string]interface{}{"command": "exit 1"}},
				map[string]interface{}{"id": "after", "needs": []interface{}{"skip"}, "uses": "shell.exec", "with": map[string]interface{}{"command": "printf after"}},
			},
		},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), InputJSON: `{"run_step":false}`, Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	steps := run["status"].(map[string]interface{})["steps"].(map[string]interface{})
	if got := steps["skip"].(map[string]interface{})["phase"]; got != "skipped" {
		t.Fatalf("expected skipped phase, got %#v", got)
	}
	if got := steps["after"].(map[string]interface{})["phase"]; got != "succeeded" {
		t.Fatalf("expected dependent step to run, got %#v", got)
	}
}

func TestCreateRunConditionCanReadFactoryVars(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "conditional-vars"},
		"spec": map[string]interface{}{"workflow": []interface{}{
			map[string]interface{}{"id": "run", "if": "${vars.enabled == 'true'}", "uses": "shell.exec", "with": map[string]interface{}{"command": "printf yes"}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Factory",
		"metadata":   map[string]interface{}{"name": "conditional-vars"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "local"},
			"providers": map[string]interface{}{"shell.exec": map[string]interface{}{"provider": "local-shell"}},
			"vars":      map[string]interface{}{"enabled": "true"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	logs, err := os.ReadFile(filepath.Join(result.RunDir, "steps", "run", "logs.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(logs) != "yes" {
		t.Fatalf("unexpected logs: %q", string(logs))
	}
}

func TestCreateRunScheduleFailure(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "bad-schedule"},
		"spec":       map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "a", "uses": "shell.exec", "needs": []interface{}{"missing"}, "with": map[string]interface{}{"command": "echo a"}}}},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected schedule failure")
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	runErr := status["error"].(map[string]interface{})
	if got := runErr["code"]; got != "WORKFLOW_SCHEDULE_FAILED" {
		t.Fatalf("expected WORKFLOW_SCHEDULE_FAILED, got %#v", got)
	}
}

func TestCreateRunShellExecFailure(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "fail-shell"},
		"spec":       map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "fail", "uses": "shell.exec", "with": map[string]interface{}{"command": "exit 7"}}}},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected shell failure")
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	if got := status["phase"]; got != "failed" {
		t.Fatalf("expected failed phase, got %#v", got)
	}
	step := status["steps"].(map[string]interface{})["fail"].(map[string]interface{})
	stepErr := step["error"].(map[string]interface{})
	if got := stepErr["code"]; got != "SHELL_COMMAND_FAILED" {
		t.Fatalf("expected SHELL_COMMAND_FAILED, got %#v", got)
	}
}

func TestCreateRunUnsupportedCapability(t *testing.T) {
	path := writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "unsupported"},
		"spec":       map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "agent", "uses": "agent.code", "with": map[string]interface{}{"goal": "test"}}}},
	})
	result, err := CreateRun(path, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected unsupported capability failure")
	}
	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	step := status["steps"].(map[string]interface{})["agent"].(map[string]interface{})
	stepErr := step["error"].(map[string]interface{})
	if got := stepErr["code"]; got != "UNSUPPORTED_CAPABILITY" {
		t.Fatalf("expected UNSUPPORTED_CAPABILITY, got %#v", got)
	}
}

func TestCreateRunFactoryResolvesBlueprint(t *testing.T) {
	factoryPath, err := millwright.FindRepoFile("examples/hello-shell/factory.mw.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}
	run := loadTestArtifact(t, result.RunPath)
	spec := run["spec"].(map[string]interface{})
	factory := spec["factory"].(map[string]interface{})
	if got := factory["name"]; got != "hello-shell-local" {
		t.Fatalf("expected factory name hello-shell-local, got %#v", got)
	}
	blueprint := spec["blueprint"].(map[string]interface{})
	if got := blueprint["name"]; got != "hello-shell" {
		t.Fatalf("expected blueprint name hello-shell, got %#v", got)
	}
}

func TestCreateRunFactoryRelativeBlueprintRef(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Blueprint", "metadata": map[string]interface{}{"name": "relative-blueprint"},
		"spec": map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "hello", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo relative"}}}},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "relative-factory"},
		"spec": map[string]interface{}{"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"}, "runtime": map[string]interface{}{"target": "local"}, "providers": map[string]interface{}{"shell.exec": map[string]interface{}{"provider": "local-shell"}}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateRun(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()}); err != nil {
		t.Fatal(err)
	}
}

func TestCreateRunFactoryMissingProviderBindingFails(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Blueprint", "metadata": map[string]interface{}{"name": "missing-provider-blueprint"},
		"spec": map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "hello", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo hello"}}}},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "missing-provider-factory"},
		"spec": map[string]interface{}{"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"}, "runtime": map[string]interface{}{"target": "local"}, "providers": map[string]interface{}{}},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected missing provider binding failure")
	}
	run := loadTestArtifact(t, result.RunPath)
	step := run["status"].(map[string]interface{})["steps"].(map[string]interface{})["hello"].(map[string]interface{})
	stepErr := step["error"].(map[string]interface{})
	if got := stepErr["code"]; got != "MISSING_PROVIDER_BINDING" {
		t.Fatalf("expected MISSING_PROVIDER_BINDING, got %#v", got)
	}
}

func TestCreateRunFactoryUnsupportedProviderFails(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Blueprint", "metadata": map[string]interface{}{"name": "bad-provider-blueprint"},
		"spec": map[string]interface{}{"workflow": []interface{}{map[string]interface{}{"id": "hello", "uses": "shell.exec", "with": map[string]interface{}{"command": "echo hello"}}}},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "bad-provider-factory"},
		"spec": map[string]interface{}{"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"}, "runtime": map[string]interface{}{"target": "local"}, "providers": map[string]interface{}{"shell.exec": map[string]interface{}{"provider": "bad-shell"}}},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := CreateRun(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected unsupported provider failure")
	}
	run := loadTestArtifact(t, result.RunPath)
	step := run["status"].(map[string]interface{})["steps"].(map[string]interface{})["hello"].(map[string]interface{})
	stepErr := step["error"].(map[string]interface{})
	if got := stepErr["code"]; got != "UNSUPPORTED_PROVIDER" {
		t.Fatalf("expected UNSUPPORTED_PROVIDER, got %#v", got)
	}
}

func TestCreateRunFactoryInvalidBlueprintRefFails(t *testing.T) {
	dir := t.TempDir()
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1", "kind": "Factory", "metadata": map[string]interface{}{"name": "missing-ref"},
		"spec": map[string]interface{}{"blueprint": map[string]interface{}{"ref": "./missing.mw.json"}, "runtime": map[string]interface{}{"target": "local"}, "providers": map[string]interface{}{}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateRun(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()}); err == nil {
		t.Fatal("expected missing factory blueprint ref to fail")
	}
}

func TestCreateRunRequiredInputMissingFails(t *testing.T) {
	blueprintPath := writeRequiredInputBlueprint(t)
	runsRoot := filepath.Join(t.TempDir(), ".mw", "runs")
	_, err := CreateRun(blueprintPath, RunOptions{RunsRoot: runsRoot, Now: fixedRunTime()})
	if err == nil {
		t.Fatal("expected missing required input to fail")
	}
	if _, statErr := os.Stat(runsRoot); !os.IsNotExist(statErr) {
		t.Fatalf("expected no runs root to be created, stat err: %v", statErr)
	}
}

func TestCreateRunInvalidInputFails(t *testing.T) {
	blueprintPath := writeRequiredInputBlueprint(t)
	_, err := CreateRun(blueprintPath, RunOptions{
		RunsRoot:  filepath.Join(t.TempDir(), ".mw", "runs"),
		InputJSON: `{"issue_url":123}`,
		Now:       fixedRunTime(),
	})
	if err == nil {
		t.Fatal("expected invalid input type to fail")
	}
}

func writeRequiredInputBlueprint(t *testing.T) string {
	return writeTempBlueprint(t, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "required-input"},
		"spec": map[string]interface{}{
			"input": map[string]interface{}{"schema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{"issue_url": map[string]interface{}{"type": "string"}},
				"required":   []interface{}{"issue_url"},
			}},
			"workflow": []interface{}{map[string]interface{}{"id": "hello", "uses": "shell.exec", "with": map[string]interface{}{"command": "printf hello"}}},
		},
	})
}

func writeTempBlueprint(t *testing.T, artifact map[string]interface{}) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "blueprint.mw.json")
	if err := writeJSONFile(path, artifact); err != nil {
		t.Fatal(err)
	}
	return path
}

func fixedRunTime() time.Time {
	return time.Date(2026, 4, 28, 19, 30, 0, 0, time.UTC)
}

func assertFileExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected file %s to exist: %v", path, err)
	}
}

func loadTestArtifact(t *testing.T, path string) map[string]interface{} {
	t.Helper()
	artifact, err := millwright.LoadArtifact(path)
	if err != nil {
		t.Fatal(err)
	}
	return artifact
}
