package execution

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type PreparedRun struct {
	Blueprint     map[string]interface{}     `json:"blueprint"`
	Factory       map[string]interface{}     `json:"factory,omitempty"`
	BlueprintPath string                     `json:"blueprint_path"`
	ArtifactPath  string                     `json:"artifact_path"`
	Run           map[string]interface{}     `json:"run"`
	RunDir        string                     `json:"run_dir"`
	RunPath       string                     `json:"run_path"`
	EventsPath    string                     `json:"events_path"`
	Bindings      map[string]ProviderBinding `json:"bindings"`
	FactoryVars   map[string]interface{}     `json:"factory_vars,omitempty"`
	Policy        RunPolicy                  `json:"policy"`
	Workflow      []interface{}              `json:"workflow"`
}

func LoadRunnableArtifact(path string) (map[string]interface{}, map[string]interface{}, string, error) {
	return loadRunnableArtifact(path)
}

func ParseRunInput(inputJSON string) (map[string]interface{}, error) { return parseRunInput(inputJSON) }

func ValidateRunInput(blueprint map[string]interface{}, input map[string]interface{}) error {
	return validateRunInput(blueprint, input)
}

func PrepareRunState(artifactPath string, options RunOptions) (*PreparedRun, error) {
	blueprint, factory, blueprintPath, err := loadRunnableArtifact(artifactPath)
	if err != nil {
		return nil, err
	}
	return PrepareRunStateFromArtifacts(artifactPath, blueprintPath, blueprint, factory, options)
}

func PrepareRunStateFromArtifacts(artifactPath, blueprintPath string, blueprint, factory map[string]interface{}, options RunOptions) (*PreparedRun, error) {
	input, err := parseRunInput(options.InputJSON)
	if err != nil {
		return nil, err
	}
	if err := validateRunInput(blueprint, input); err != nil {
		return nil, err
	}
	now := options.Now
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	blueprintName := millwright.MetadataString(blueprint, "name", "blueprint")
	blueprintVersion := millwright.MetadataString(blueprint, "version", "")
	runID := makeRunID(now, blueprintName)
	invocationID := "inv_" + runID
	runsRoot := options.RunsRoot
	if runsRoot == "" {
		runsRoot = filepath.Join(".millwright", "runs")
	}
	if absRoot, absErr := filepath.Abs(runsRoot); absErr == nil {
		runsRoot = absRoot
	}
	runDir := filepath.Join(runsRoot, runID)
	if err := os.MkdirAll(filepath.Join(runDir, "steps"), 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(runDir, "artifacts"), 0755); err != nil {
		return nil, err
	}
	invocation := map[string]interface{}{
		"id":      invocationID,
		"trigger": map[string]interface{}{"type": "manual", "source": "cli"},
		"input":   input,
	}
	run := map[string]interface{}{
		"$schema":    "https://millwright.run/schemas/v0.1/run.schema.json",
		"millwright": "0.1",
		"kind":       "Run",
		"metadata":   map[string]interface{}{"name": runID},
		"spec": map[string]interface{}{
			"blueprint":  map[string]interface{}{"ref": blueprintPath, "name": blueprintName, "version": blueprintVersion},
			"invocation": invocation,
		},
		"status": map[string]interface{}{
			"phase": "pending", "steps": map[string]interface{}{}, "output": map[string]interface{}{}, "artifacts": map[string]interface{}{}, "error": nil,
		},
	}
	if factory != nil {
		run["spec"].(map[string]interface{})["factory"] = map[string]interface{}{"ref": artifactPath, "name": millwright.MetadataString(factory, "name", "factory")}
	}
	if blueprintVersion == "" {
		delete(run["spec"].(map[string]interface{})["blueprint"].(map[string]interface{}), "version")
	}
	if err := millwright.ValidateArtifact(run); err != nil {
		return nil, fmt.Errorf("generated run failed validation: %w", err)
	}
	runPath := filepath.Join(runDir, "run.json")
	eventsPath := filepath.Join(runDir, "events.jsonl")
	if err := writeJSONFile(filepath.Join(runDir, "invocation.json"), invocation); err != nil {
		return nil, err
	}
	if err := writeJSONFile(runPath, run); err != nil {
		return nil, err
	}
	if err := writeJSONFile(filepath.Join(runDir, "output.json"), map[string]interface{}{}); err != nil {
		return nil, err
	}
	if err := writeInitialEvents(eventsPath, now, invocationID, runID); err != nil {
		return nil, err
	}
	workflow, _ := blueprint["spec"].(map[string]interface{})["workflow"].([]interface{})
	return &PreparedRun{
		Blueprint: blueprint, Factory: factory, BlueprintPath: blueprintPath, ArtifactPath: artifactPath,
		Run: run, RunDir: runDir, RunPath: runPath, EventsPath: eventsPath,
		Bindings: providerBindings(factory), FactoryVars: extractFactoryVars(factory), Policy: extractRunPolicy(factory), Workflow: workflow,
	}, nil
}

func ExecutePreparedStep(prepared *PreparedRun, step map[string]interface{}, stepFunc StepFunc, verbose bool, registry ProviderRegistry) error {
	return executeStep(step, prepared.Run, prepared.RunDir, prepared.EventsPath, prepared.Bindings, registry, prepared.FactoryVars, prepared.Policy, stepFunc, verbose)
}

func ExecutePreparedStepOnce(prepared *PreparedRun, step map[string]interface{}, stepFunc StepFunc, verbose bool, registry ProviderRegistry) error {
	return executeStep(stripStepRetry(step), prepared.Run, prepared.RunDir, prepared.EventsPath, prepared.Bindings, registry, prepared.FactoryVars, prepared.Policy, stepFunc, verbose)
}

func stripStepRetry(step map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(step))
	for key, value := range step {
		if key == "retry" {
			continue
		}
		if key == "do" {
			if children, ok := value.([]interface{}); ok {
				stripped := make([]interface{}, 0, len(children))
				for _, raw := range children {
					if child, ok := raw.(map[string]interface{}); ok {
						stripped = append(stripped, stripStepRetry(child))
					} else {
						stripped = append(stripped, raw)
					}
				}
				out[key] = stripped
				continue
			}
		}
		out[key] = value
	}
	return out
}

func FinalizePreparedRun(prepared *PreparedRun) (map[string]interface{}, error) {
	status := prepared.Run["status"].(map[string]interface{})
	output, err := materializeRunOutput(prepared.Blueprint, prepared.Run)
	if err != nil {
		status["phase"] = "failed"
		status["completed_at"] = time.Now().UTC().Format(time.RFC3339)
		status["error"] = map[string]interface{}{"code": "OUTPUT_MATERIALIZATION_FAILED", "message": err.Error(), "retryable": false}
		_ = writeJSONFile(prepared.RunPath, prepared.Run)
		return nil, err
	}
	status["output"] = output
	status["phase"] = "succeeded"
	status["completed_at"] = time.Now().UTC().Format(time.RFC3339)
	status["error"] = nil
	if err := writeJSONFile(filepath.Join(prepared.RunDir, "output.json"), status["output"]); err != nil {
		return nil, err
	}
	if err := appendEvent(prepared.EventsPath, map[string]interface{}{"type": "run.completed", "status": "succeeded", "time": time.Now().UTC().Format(time.RFC3339)}); err != nil {
		return nil, err
	}
	if err := writeJSONFile(prepared.RunPath, prepared.Run); err != nil {
		return nil, err
	}
	return output, nil
}

func FailPreparedRun(prepared *PreparedRun, code, message, stepID string) error {
	if onDisk, err := millwright.LoadArtifact(prepared.RunPath); err == nil {
		prepared.Run = millwright.NormalizeArtifact(onDisk)
	}
	status := prepared.Run["status"].(map[string]interface{})
	status["phase"] = "failed"
	status["completed_at"] = time.Now().UTC().Format(time.RFC3339)
	errorObject := map[string]interface{}{"code": code, "message": message, "retryable": false}
	if stepID != "" {
		errorObject["step_id"] = stepID
	}
	status["error"] = errorObject
	_ = appendEvent(prepared.EventsPath, map[string]interface{}{"type": "run.failed", "error": errorObject, "time": time.Now().UTC().Format(time.RFC3339)})
	return writeJSONFile(prepared.RunPath, prepared.Run)
}

func StepRetry(step map[string]interface{}) (int, time.Duration) { return parseStepRetry(step) }

func BuildProviderRegistry(artifactPath string, providerDirs, providerFiles []string) (ProviderRegistry, error) {
	r := NewLocalRunner()
	for _, dir := range providerDirs {
		if err := r.RegisterProvidersDir(dir); err != nil {
			return ProviderRegistry{}, err
		}
	}
	for _, file := range providerFiles {
		if err := r.RegisterProviderFile(file); err != nil {
			return ProviderRegistry{}, err
		}
	}
	if artifactPath != "" {
		if err := r.RegisterFactoryLocalProviders(artifactPath); err != nil {
			return ProviderRegistry{}, err
		}
	}
	return r.registry, nil
}

func PersistPreparedRun(prepared *PreparedRun) error {
	if err := writeJSONFile(prepared.RunPath, prepared.Run); err != nil {
		return err
	}
	_ = writeRunManifest(prepared.RunDir, prepared.Run)
	return nil
}
