package execution

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type BundleScenario struct {
	Name               string                            `json:"name"`
	Input              map[string]interface{}            `json:"input,omitempty"`
	ExpectSuccess      *bool                             `json:"expect_success,omitempty"`
	ExpectedRunError   string                            `json:"expected_run_error_code,omitempty"`
	ExpectedStepErrors map[string]string                 `json:"expected_step_error_codes,omitempty"`
	ExpectedStepPhases map[string]string                 `json:"expected_step_phases,omitempty"`
	StepOutputs        map[string]map[string]interface{} `json:"step_outputs,omitempty"`
}

type BundleScenarioResult struct {
	File  string `json:"file"`
	Name  string `json:"name"`
	Valid bool   `json:"valid"`
	Error string `json:"error,omitempty"`
}

type BundleTestResult struct {
	BundleDir string                 `json:"bundle_dir"`
	Checks    []string               `json:"checks"`
	Scenarios []BundleScenarioResult `json:"scenarios"`
}

func TestBundle(path string) (BundleTestResult, error) {
	bundleDir, err := resolveBundleDir(path)
	if err != nil {
		return BundleTestResult{}, err
	}
	result := BundleTestResult{BundleDir: bundleDir, Checks: []string{}, Scenarios: []BundleScenarioResult{}}

	blueprintPath := filepath.Join(bundleDir, "blueprint.mw.json")
	factoryPath := filepath.Join(bundleDir, "factory.mw.json")
	if _, err := os.Stat(blueprintPath); err != nil {
		return result, fmt.Errorf("bundle missing blueprint.mw.json: %s", bundleDir)
	}
	if _, err := os.Stat(factoryPath); err != nil {
		return result, fmt.Errorf("bundle missing factory.mw.json: %s", bundleDir)
	}

	if _, err := Doctor(bundleDir); err != nil {
		return result, err
	}
	result.Checks = append(result.Checks, "doctor")
	if _, err := Lint(bundleDir); err != nil {
		return result, err
	}
	result.Checks = append(result.Checks, "lint")

	testsDir := filepath.Join(bundleDir, "tests")
	entries, err := os.ReadDir(testsDir)
	if err != nil {
		if os.IsNotExist(err) {
			result.Checks = append(result.Checks, "no scenarios (tests/ missing)")
			return result, nil
		}
		return result, err
	}

	_, factory, _, err := LoadRunnableArtifact(factoryPath)
	if err != nil {
		return result, err
	}
	bindings := providerBindings(factory)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		full := filepath.Join(testsDir, e.Name())
		sr := BundleScenarioResult{File: full, Valid: false}
		data, err := os.ReadFile(full)
		if err != nil {
			sr.Error = err.Error()
			result.Scenarios = append(result.Scenarios, sr)
			continue
		}
		var scenario BundleScenario
		if err := json.Unmarshal(data, &scenario); err != nil {
			sr.Error = fmt.Sprintf("invalid JSON: %v", err)
			result.Scenarios = append(result.Scenarios, sr)
			continue
		}
		sr.Name = scenario.Name
		if strings.TrimSpace(scenario.Name) == "" {
			sr.Error = "missing required field: name"
			result.Scenarios = append(result.Scenarios, sr)
			continue
		}
		runner := NewLocalRunner()
		if err := executeScenarioWithMocks(runner, factoryPath, bindings, scenario); err != nil {
			sr.Error = err.Error()
			result.Scenarios = append(result.Scenarios, sr)
			continue
		}
		sr.Valid = true
		result.Scenarios = append(result.Scenarios, sr)
	}
	return result, nil
}

func executeScenarioWithMocks(runner *LocalRunner, artifactPath string, bindings map[string]ProviderBinding, scenario BundleScenario) error {
	mockProviders := map[string]*scenarioMockProvider{}
	for capability, binding := range bindings {
		name := binding.Provider
		if strings.TrimSpace(name) == "" {
			continue
		}
		mp := mockProviders[name]
		if mp == nil {
			mp = &scenarioMockProvider{name: name, capabilities: map[string]bool{}, stepOutputs: scenario.StepOutputs}
			mockProviders[name] = mp
		}
		mp.capabilities[capability] = true
	}
	for _, mp := range mockProviders {
		runner.RegisterProvider(mp)
	}

	inputJSON := "{}"
	if scenario.Input != nil {
		b, err := json.Marshal(scenario.Input)
		if err != nil {
			return err
		}
		inputJSON = string(b)
	}
	runsRoot := filepath.Join(os.TempDir(), "mw-test-bundle-runs")
	runResult, err := runner.RunFile(artifactPath, RunOptions{InputJSON: inputJSON, RunsRoot: runsRoot})
	expectSuccess := true
	if scenario.ExpectSuccess != nil {
		expectSuccess = *scenario.ExpectSuccess
	}
	if expectSuccess && err != nil {
		return fmt.Errorf("expected success, got error: %v", err)
	}
	if !expectSuccess && err == nil {
		return fmt.Errorf("expected failure, got success")
	}
	if runResult.RunPath == "" {
		return nil
	}
	runArtifact, loadErr := millwright.LoadArtifact(runResult.RunPath)
	if loadErr != nil {
		return loadErr
	}
	status, _ := runArtifact["status"].(map[string]interface{})
	if scenario.ExpectedRunError != "" {
		errObj, _ := status["error"].(map[string]interface{})
		code, _ := errObj["code"].(string)
		if code != scenario.ExpectedRunError {
			return fmt.Errorf("expected run error code %q, got %q", scenario.ExpectedRunError, code)
		}
	}
	steps, _ := status["steps"].(map[string]interface{})
	if len(scenario.ExpectedStepErrors) > 0 {
		for stepID, want := range scenario.ExpectedStepErrors {
			step, _ := steps[stepID].(map[string]interface{})
			errObj, _ := step["error"].(map[string]interface{})
			got, _ := errObj["code"].(string)
			if got != want {
				return fmt.Errorf("expected step %q error code %q, got %q", stepID, want, got)
			}
		}
	}
	if len(scenario.ExpectedStepPhases) > 0 {
		for stepID, want := range scenario.ExpectedStepPhases {
			step, _ := steps[stepID].(map[string]interface{})
			got, _ := step["phase"].(string)
			if got != want {
				return fmt.Errorf("expected step %q phase %q, got %q", stepID, want, got)
			}
		}
	}
	return nil
}

// scenarioMockProvider deterministically returns per-step outputs from scenario fixtures.
type scenarioMockProvider struct {
	name         string
	capabilities map[string]bool
	stepOutputs  map[string]map[string]interface{}
}

func (p *scenarioMockProvider) Name() string { return p.name }
func (p *scenarioMockProvider) Supports(capability string) bool {
	return p.capabilities[capability]
}
func (p *scenarioMockProvider) Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error) {
	outputs := map[string]interface{}{}
	if p.stepOutputs != nil {
		if step, ok := p.stepOutputs[ctx.StepID]; ok && step != nil {
			outputs = step
		} else {
			for k, v := range p.stepOutputs {
				if v != nil && strings.HasSuffix(ctx.StepID, "_"+k) {
					outputs = v
					break
				}
			}
		}
	}
	return ProviderResult{Outputs: outputs, Artifacts: map[string]interface{}{}, Logs: ""}, nil
}

func resolveBundleDir(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return path, nil
	}
	return filepath.Dir(path), nil
}
