package execution

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type executionExpected struct {
	ExpectSuccess   bool              `json:"expect_success"`
	ExpectedStepIDs []string          `json:"expected_step_ids"`
	RunErrorCode    string            `json:"run_error_code"`
	StepErrorCodes  map[string]string `json:"step_error_codes"`
	StepPhases      map[string]string `json:"step_phases"`
}

func TestExecutionConformanceFixtures(t *testing.T) {
	fixturesRoot, err := millwright.FindRepoFile("protocol/conformance/execution/fixtures")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(fixturesRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(fixturesRoot, name)
			target := filepath.Join(dir, "blueprint.mw.json")
			if _, err := os.Stat(filepath.Join(dir, "factory.mw.json")); err == nil {
				target = filepath.Join(dir, "factory.mw.json")
			}
			inputJSON := ""
			if input, err := os.ReadFile(filepath.Join(dir, "input.json")); err == nil {
				inputJSON = string(input)
			}
			expectedData, err := os.ReadFile(filepath.Join(dir, "expected.json"))
			if err != nil {
				t.Fatal(err)
			}
			var expected executionExpected
			if err := json.Unmarshal(expectedData, &expected); err != nil {
				t.Fatal(err)
			}

			result, runErr := CreateRun(target, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), InputJSON: inputJSON, Now: fixedRunTime()})
			if expected.ExpectSuccess && runErr != nil {
				t.Fatalf("expected success, got error: %v", runErr)
			}
			if !expected.ExpectSuccess && runErr == nil {
				t.Fatalf("expected failure")
			}

			run := loadTestArtifact(t, result.RunPath)
			status := run["status"].(map[string]interface{})
			steps := status["steps"].(map[string]interface{})
			for _, stepID := range expected.ExpectedStepIDs {
				if _, ok := steps[stepID]; !ok {
					t.Fatalf("missing expected step id %q", stepID)
				}
			}
			if expected.RunErrorCode != "" {
				errObj, _ := status["error"].(map[string]interface{})
				if got := errObj["code"]; got != expected.RunErrorCode {
					t.Fatalf("run error code mismatch: got %#v want %q", got, expected.RunErrorCode)
				}
			}
			for stepID, wantCode := range expected.StepErrorCodes {
				step, ok := steps[stepID].(map[string]interface{})
				if !ok {
					t.Fatalf("missing expected step %q", stepID)
				}
				stepErr, _ := step["error"].(map[string]interface{})
				if got := stepErr["code"]; got != wantCode {
					t.Fatalf("step %q error code mismatch: got %#v want %q", stepID, got, wantCode)
				}
			}
			for stepID, wantPhase := range expected.StepPhases {
				step, ok := steps[stepID].(map[string]interface{})
				if !ok {
					t.Fatalf("missing expected step %q", stepID)
				}
				if got := step["phase"]; got != wantPhase {
					t.Fatalf("step %q phase mismatch: got %#v want %q", stepID, got, wantPhase)
				}
			}
		})
	}
}
