package temporal

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	millwright "github.com/millwright-run/millwright/sdk/go"
	"github.com/millwright-run/millwright/sdk/go/execution"
)

type executionExpected struct {
	ExpectSuccess   bool              `json:"expect_success"`
	ExpectedStepIDs []string          `json:"expected_step_ids"`
	RunErrorCode    string            `json:"run_error_code"`
	StepErrorCodes  map[string]string `json:"step_error_codes"`
	StepPhases      map[string]string `json:"step_phases"`
}

func TestTemporalExecutionConformanceFixtures(t *testing.T) {
	if os.Getenv("MW_TEMPORAL_TEST") != "1" {
		t.Skip("set MW_TEMPORAL_TEST=1 to run Temporal execution conformance")
	}
	if _, err := exec.LookPath("temporal"); err != nil {
		t.Skip("temporal CLI is required for Temporal execution conformance")
	}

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

			blueprint, factory, blueprintPath, err := execution.LoadRunnableArtifact(target)
			if err != nil {
				t.Fatal(err)
			}
			cfg := DefaultConfig()
			cfg.TaskQueue = "millwright-conformance-" + name
			result, runErr := RunLocal(context.Background(), cfg, RunRequest{
				ArtifactPath:  target,
				BlueprintPath: blueprintPath,
				Blueprint:     blueprint,
				Factory:       factory,
				InputJSON:     inputJSON,
			})
			if expected.ExpectSuccess {
				if runErr != nil {
					t.Fatalf("expected success, got error: %v", runErr)
				}
				if result.Phase != "succeeded" {
					t.Fatalf("expected succeeded phase, got %q", result.Phase)
				}
			} else {
				if runErr != nil {
					// acceptable failure shape (activity/workflow returned error)
				} else if result.Phase != "failed" {
					t.Fatalf("expected failure, got phase %q", result.Phase)
				}
			}
			if result.RunDir == "" {
				return
			}
			runPath := filepath.Join(result.RunDir, "run.json")
			run := loadTestArtifact(t, runPath)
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

func loadTestArtifact(t *testing.T, path string) map[string]interface{} {
	t.Helper()
	artifact, err := millwright.LoadArtifact(path)
	if err != nil {
		t.Fatalf("load artifact %s: %v", path, err)
	}
	artifact = millwright.NormalizeArtifact(artifact)
	return artifact
}
