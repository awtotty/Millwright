package execution

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	millwright "github.com/millwright-run/millwright/sdk/go"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

type RunOptions struct {
	InputJSON string
	RunsRoot  string
	Now       time.Time
	NoExecute bool
	Verbose   bool
	StepFunc  StepFunc
}

type RunResult struct {
	RunID   string
	RunDir  string
	RunPath string
	Phase   string
	Output  map[string]interface{}
}

// StepFunc is a callback invoked for step lifecycle events during a run.
// If StepFunc is set in RunOptions, it is called for each step transition.
type StepFunc func(event StepEvent)

// StepEvent represents a step lifecycle transition during a run.
type StepEvent struct {
	StepID   string                 // step id
	Uses     string                 // capability
	Phase    string                 // running, succeeded, failed, skipped
	Provider string                 // provider name (if resolved)
	Duration time.Duration          // time taken (for succeeded/failed)
	Outputs  map[string]interface{} // step outputs (for succeeded)
	Error    string                 // error message (for failed)
	Reason   string                 // skip reason (for skipped)
}

func RunCommand(blueprintPath string, options RunOptions) error {
	result, err := NewLocalRunner().RunFile(blueprintPath, options)
	if err != nil {
		return err
	}
	fmt.Printf("created run: %s\n", result.RunDir)
	return nil
}

// CreateRun creates and executes a local run using the default local runner.
// Prefer NewLocalRunner().RunFile when embedding mw so custom providers can be
// registered on the runner.
func CreateRun(artifactPath string, options RunOptions) (RunResult, error) {
	return NewLocalRunner().RunFile(artifactPath, options)
}

func createRunWithRegistry(artifactPath string, options RunOptions, registry ProviderRegistry) (RunResult, error) {
	blueprint, factory, blueprintPath, err := loadRunnableArtifact(artifactPath)
	if err != nil {
		return RunResult{}, err
	}

	input, err := parseRunInput(options.InputJSON)
	if err != nil {
		return RunResult{}, err
	}
	if err := validateRunInput(blueprint, input); err != nil {
		return RunResult{}, err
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
	runDir := filepath.Join(runsRoot, runID)
	if err := os.MkdirAll(filepath.Join(runDir, "steps"), 0755); err != nil {
		return RunResult{}, err
	}
	if err := os.MkdirAll(filepath.Join(runDir, "artifacts"), 0755); err != nil {
		return RunResult{}, err
	}

	invocation := map[string]interface{}{
		"id": invocationID,
		"trigger": map[string]interface{}{
			"type":   "manual",
			"source": "cli",
		},
		"input": input,
	}
	run := map[string]interface{}{
		"$schema":    "https://millwright.run/schemas/v0.1/run.schema.json",
		"millwright": "0.1",
		"kind":       "Run",
		"metadata": map[string]interface{}{
			"name": runID,
		},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{
				"ref":     blueprintPath,
				"name":    blueprintName,
				"version": blueprintVersion,
			},
			"invocation": invocation,
		},
		"status": map[string]interface{}{
			"phase":     "pending",
			"steps":     map[string]interface{}{},
			"output":    map[string]interface{}{},
			"artifacts": map[string]interface{}{},
			"error":     nil,
		},
	}
	if factory != nil {
		run["spec"].(map[string]interface{})["factory"] = map[string]interface{}{
			"ref":  artifactPath,
			"name": millwright.MetadataString(factory, "name", "factory"),
		}
	}
	if blueprintVersion == "" {
		delete(run["spec"].(map[string]interface{})["blueprint"].(map[string]interface{}), "version")
	}
	if err := millwright.ValidateArtifact(run); err != nil {
		return RunResult{}, fmt.Errorf("generated run failed validation: %w", err)
	}

	if err := writeJSONFile(filepath.Join(runDir, "invocation.json"), invocation); err != nil {
		return RunResult{}, err
	}
	runPath := filepath.Join(runDir, "run.json")
	if err := writeJSONFile(runPath, run); err != nil {
		return RunResult{}, err
	}
	if err := writeJSONFile(filepath.Join(runDir, "output.json"), map[string]interface{}{}); err != nil {
		return RunResult{}, err
	}
	eventsPath := filepath.Join(runDir, "events.jsonl")
	if err := writeInitialEvents(eventsPath, now, invocationID, runID); err != nil {
		return RunResult{}, err
	}
	_ = writeRunManifest(runDir, run)

	result := RunResult{RunID: runID, RunDir: runDir, RunPath: runPath}
	if options.NoExecute {
		return result, nil
	}
	bindings := providerBindings(factory)
	factoryVars := extractFactoryVars(factory)
	policy := extractRunPolicy(factory)
	if err := executeRun(blueprint, run, runDir, runPath, eventsPath, bindings, registry, factoryVars, policy, options.StepFunc, options.Verbose); err != nil {
		result.Phase = "failed"
		return result, err
	}
	// Populate final phase and output from the run record.
	if status, ok := run["status"].(map[string]interface{}); ok {
		if phase, ok := status["phase"].(string); ok {
			result.Phase = phase
		}
		if output, ok := status["output"].(map[string]interface{}); ok {
			result.Output = output
		}
	}
	return result, nil
}

func loadRunnableArtifact(artifactPath string) (blueprint map[string]interface{}, factory map[string]interface{}, blueprintPath string, err error) {
	artifact, err := millwright.LoadArtifact(artifactPath)
	if err != nil {
		return nil, nil, "", err
	}
	artifact = millwright.NormalizeArtifact(artifact)
	kind, err := millwright.Kind(artifact)
	if err != nil {
		return nil, nil, "", err
	}
	if err := millwright.ValidateArtifact(artifact); err != nil {
		return nil, nil, "", err
	}

	switch kind {
	case "Blueprint":
		return artifact, nil, artifactPath, nil
	case "Factory":
		blueprintPath, err := resolveFactoryBlueprintRef(artifactPath, artifact)
		if err != nil {
			return nil, nil, "", err
		}
		blueprint, err := millwright.LoadArtifact(blueprintPath)
		if err != nil {
			return nil, nil, "", err
		}
		blueprint = millwright.NormalizeArtifact(blueprint)
		blueprintKind, err := millwright.Kind(blueprint)
		if err != nil {
			return nil, nil, "", err
		}
		if blueprintKind != "Blueprint" {
			return nil, nil, "", fmt.Errorf("factory blueprint ref must point to a Blueprint, got %s", blueprintKind)
		}
		if err := millwright.ValidateArtifact(blueprint); err != nil {
			return nil, nil, "", err
		}
		return blueprint, artifact, blueprintPath, nil
	default:
		return nil, nil, "", fmt.Errorf("mw run expects a Blueprint or Factory artifact, got %s", kind)
	}
}

func resolveFactoryBlueprintRef(factoryPath string, factory map[string]interface{}) (string, error) {
	spec, _ := factory["spec"].(map[string]interface{})
	blueprint, _ := spec["blueprint"].(map[string]interface{})
	ref, _ := blueprint["ref"].(string)
	if ref == "" {
		return "", fmt.Errorf("factory blueprint.ref is required for local runs")
	}
	if filepath.IsAbs(ref) {
		return ref, nil
	}
	return filepath.Clean(filepath.Join(filepath.Dir(factoryPath), ref)), nil
}

func parseRunInput(inputJSON string) (map[string]interface{}, error) {
	if strings.TrimSpace(inputJSON) == "" {
		return map[string]interface{}{}, nil
	}
	var input interface{}
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		return nil, fmt.Errorf("parse --input JSON: %w", err)
	}
	obj, ok := input.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("--input must be a JSON object, e.g. --input '{\"name\":\"value\"}'")
	}
	return obj, nil
}

func validateRunInput(blueprint map[string]interface{}, input map[string]interface{}) error {
	spec, _ := blueprint["spec"].(map[string]interface{})
	inputContract, _ := spec["input"].(map[string]interface{})
	schemaObject, _ := inputContract["schema"].(map[string]interface{})
	if schemaObject == nil {
		schemaObject = millwright.EmptyObjectSchema()
	}
	schemaBytes, err := json.Marshal(schemaObject)
	if err != nil {
		return err
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("memory://mw/input.schema.json", bytes.NewReader(schemaBytes)); err != nil {
		return err
	}
	schema, err := compiler.Compile("memory://mw/input.schema.json")
	if err != nil {
		return fmt.Errorf("compile input schema: %w", err)
	}
	if err := schema.Validate(input); err != nil {
		return fmt.Errorf("input validation failed: %s", formatSchemaError(err))
	}
	return nil
}

func formatSchemaError(err error) string {
	msg := err.Error()
	// Strip the jsonschema URL prefix for readability.
	msg = strings.Replace(msg, "memory://mw/input.schema.json", "input", 1)
	msg = strings.Replace(msg, "memory://mw/output.schema.json", "output", 1)
	msg = strings.Replace(msg, "https://millwright.run/schemas/v0.1/shared.schema.json#/", "", -1)
	// Make common jsonschema messages more actionable.
	if strings.Contains(msg, "missing properties") {
		if idx := strings.Index(msg, "missing properties:"); idx >= 0 {
			detail := msg[idx:]
			return "required field(s) missing: " + strings.TrimPrefix(detail, "missing properties:")
		}
	}
	if strings.Contains(msg, "additionalProperties") || strings.Contains(msg, "additional properties") {
		return "unexpected field in input or output — check your field names against the schema"
	}
	// Type mismatches: "expected integer, but got string" etc.
	if strings.Contains(msg, "/type:") {
		// jsonschema format: "jsonschema: '/count' does not validate with input#/properties/count/type: expected integer, but got string"
		var path string
		if idx := strings.Index(msg, "jsonschema: '"); idx >= 0 {
			path = msg[idx+len("jsonschema: '"):]
			if endIdx := strings.Index(path, "'"); endIdx >= 0 {
				path = path[:endIdx]
			}
		}
		var detail string
		if idx := strings.Index(msg, "/type: "); idx >= 0 {
			detail = msg[idx+len("/type: "):]
		}
		if detail == "" {
			detail = msg
		}
		if path != "" && path != "/" {
			return "type mismatch at " + path + ": " + detail
		}
		return "type mismatch: " + detail
	}
	// Pattern/enum/format mismatches.
	if strings.Contains(msg, "does not validate with") {
		// Generic format: strip the jsonschema internals.
		parts := strings.SplitN(msg, ": ", 2)
		if len(parts) == 2 {
			return parts[1]
		}
	}
	return msg
}

func makeRunID(now time.Time, blueprintName string) string {
	return "run_" + now.Format("20060102_150405") + "_" + sanitizeRunPart(blueprintName)
}

var runPartPattern = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func sanitizeRunPart(value string) string {
	value = strings.Trim(runPartPattern.ReplaceAllString(value, "_"), "_")
	if value == "" {
		return "blueprint"
	}
	return value
}

func writeJSONFile(path string, value interface{}) error {
	data, err := millwright.MarshalCanonical(value)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}

func executeRun(blueprint, run map[string]interface{}, runDir, runPath, eventsPath string, bindings map[string]ProviderBinding, registry ProviderRegistry, factoryVars map[string]interface{}, policy RunPolicy, stepFunc StepFunc, verbose bool) error {
	status := run["status"].(map[string]interface{})
	status["phase"] = "running"
	status["started_at"] = time.Now().UTC().Format(time.RFC3339)
	_ = writeJSONFile(runPath, run)
	_ = writeRunManifest(runDir, run)

	workflow, _ := blueprint["spec"].(map[string]interface{})["workflow"].([]interface{})
	scheduled, err := ScheduleWorkflow(workflow)
	if err != nil {
		status["phase"] = "failed"
		status["completed_at"] = time.Now().UTC().Format(time.RFC3339)
		status["error"] = map[string]interface{}{"code": "WORKFLOW_SCHEDULE_FAILED", "message": err.Error(), "retryable": false}
		_ = writeJSONFile(runPath, run)
		return err
	}
	for _, scheduledStep := range scheduled {
		step := scheduledStep.Step
		if err := executeStep(step, run, runDir, eventsPath, bindings, registry, factoryVars, policy, stepFunc, verbose); err != nil {
			status["phase"] = "failed"
			status["completed_at"] = time.Now().UTC().Format(time.RFC3339)
			status["error"] = map[string]interface{}{
				"code":      "STEP_FAILED",
				"message":   err.Error(),
				"step_id":   millwright.StepString(step, "id"),
				"retryable": false,
			}
			_ = writeJSONFile(runPath, run)
			return err
		}
		if err := writeJSONFile(runPath, run); err != nil {
			return err
		}
		_ = writeRunManifest(runDir, run)
	}

	output, err := materializeRunOutput(blueprint, run)
	if err != nil {
		status["phase"] = "failed"
		status["completed_at"] = time.Now().UTC().Format(time.RFC3339)
		status["error"] = map[string]interface{}{"code": "OUTPUT_MATERIALIZATION_FAILED", "message": err.Error(), "retryable": false}
		_ = writeJSONFile(runPath, run)
		return err
	}
	status["output"] = output
	status["phase"] = "succeeded"
	status["completed_at"] = time.Now().UTC().Format(time.RFC3339)
	status["error"] = nil
	if err := writeJSONFile(filepath.Join(runDir, "output.json"), status["output"]); err != nil {
		return err
	}
	if err := appendEvent(eventsPath, map[string]interface{}{
		"type":   "run.completed",
		"status": "succeeded",
		"time":   time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return err
	}
	if err := writeJSONFile(runPath, run); err != nil {
		return err
	}
	_ = writeRunManifest(runDir, run)
	return nil
}

func executeStep(step, run map[string]interface{}, runDir, eventsPath string, bindings map[string]ProviderBinding, registry ProviderRegistry, factoryVars map[string]interface{}, policy RunPolicy, stepFunc StepFunc, verbose bool) error {
	stepID := millwright.StepString(step, "id")
	steps := run["status"].(map[string]interface{})["steps"].(map[string]interface{})
	if condition, _ := step["if"].(string); strings.TrimSpace(condition) != "" {
		shouldRun, err := EvaluatePredicate(condition, expressionContextWithVars(run, factoryVars))
		if err != nil {
			code := "CONDITION_EVALUATION_FAILED"
			if strings.Contains(err.Error(), "did not resolve to a boolean") {
				code = "CONDITION_NOT_BOOLEAN"
			}
			stepStatus := map[string]interface{}{
				"phase":        "failed",
				"completed_at": time.Now().UTC().Format(time.RFC3339),
				"outputs":      map[string]interface{}{},
				"artifacts":    map[string]interface{}{},
				"error": map[string]interface{}{
					"code":      code,
					"message":   err.Error(),
					"retryable": false,
				},
			}
			steps[stepID] = stepStatus
			_ = appendEvent(eventsPath, map[string]interface{}{"type": "step.failed", "step_id": stepID, "error": stepStatus["error"], "time": time.Now().UTC().Format(time.RFC3339)})
			return err
		}
		if !shouldRun {
			stepStatus := map[string]interface{}{
				"phase":        "skipped",
				"reason":       "condition_false",
				"condition":    condition,
				"completed_at": time.Now().UTC().Format(time.RFC3339),
				"outputs":      map[string]interface{}{},
				"artifacts":    map[string]interface{}{},
				"error":        nil,
			}
			steps[stepID] = stepStatus
			if stepFunc != nil {
				stepFunc(StepEvent{StepID: stepID, Uses: millwright.StepString(step, "uses"), Phase: "skipped", Reason: "condition_false"})
			}
			return appendEvent(eventsPath, map[string]interface{}{"type": "step.skipped", "step_id": stepID, "condition": condition, "time": time.Now().UTC().Format(time.RFC3339)})
		}
	}
	if _, ok := step["for_each"]; ok {
		return executeForEachStep(step, run, runDir, eventsPath, bindings, registry, factoryVars, policy, stepFunc, verbose)
	}
	if _, ok := step["while"]; ok {
		return executeWhileStep(step, run, runDir, eventsPath, bindings, registry, factoryVars, policy, stepFunc, verbose)
	}

	stepDir := filepath.Join(runDir, "steps", stepID)
	if err := os.MkdirAll(stepDir, 0755); err != nil {
		return err
	}
	interpolatedStep, err := interpolateStep(step, run, factoryVars)
	if err != nil {
		return err
	}
	step = interpolatedStep
	uses := millwright.StepString(step, "uses")
	if policy.ReadOnly && capabilityIsWrite(uses, policy) {
		err := fmt.Errorf("step %q uses write-capable capability %q while factory policy.read_only=true", stepID, uses)
		stepStatus := map[string]interface{}{
			"phase":        "failed",
			"completed_at": time.Now().UTC().Format(time.RFC3339),
			"outputs":      map[string]interface{}{},
			"artifacts":    map[string]interface{}{},
			"error": map[string]interface{}{
				"code":      "READ_ONLY_POLICY_VIOLATION",
				"message":   err.Error(),
				"retryable": false,
			},
		}
		steps[stepID] = stepStatus
		_ = appendEvent(eventsPath, map[string]interface{}{"type": "step.failed", "step_id": stepID, "error": stepStatus["error"], "time": time.Now().UTC().Format(time.RFC3339)})
		return err
	}
	stepStartTime := time.Now()
	tracePath := filepath.Join(stepDir, "trace.log")
	_ = os.WriteFile(tracePath, []byte(""), 0644)
	appendStepTrace(stepDir, "STEP_START", map[string]interface{}{
		"step_id":    stepID,
		"uses":       uses,
		"run_dir":    runDir,
		"step_dir":   stepDir,
		"started_at": stepStartTime.UTC().Format(time.RFC3339),
	})
	stepStatus := map[string]interface{}{
		"phase":      "running",
		"started_at": stepStartTime.UTC().Format(time.RFC3339),
		"outputs":    map[string]interface{}{},
		"artifacts":  map[string]interface{}{},
		"error":      nil,
	}
	steps[stepID] = stepStatus
	_ = appendEvent(eventsPath, map[string]interface{}{"type": "step.started", "step_id": stepID, "time": time.Now().UTC().Format(time.RFC3339)})
	if stepFunc != nil {
		stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "running"})
	}
	provider, binding, err := registry.Resolve(uses, bindings)
	if err != nil {
		appendStepTrace(stepDir, "PROVIDER_RESOLVE_FAILED", map[string]interface{}{"error": err.Error()})
		stepStatus["phase"] = "failed"
		stepStatus["completed_at"] = time.Now().UTC().Format(time.RFC3339)
		stepStatus["error"] = providerError(err)
		_ = appendEvent(eventsPath, map[string]interface{}{"type": "step.failed", "step_id": stepID, "error": stepStatus["error"], "time": time.Now().UTC().Format(time.RFC3339)})
		if stepFunc != nil {
			stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "failed", Error: err.Error()})
		}
		return err
	}

	with, _ := step["with"].(map[string]interface{})
	_ = writeJSONFile(filepath.Join(stepDir, "input.resolved.json"), with)
	if err := validateStepInputContract(step, with); err != nil {
		appendStepTrace(stepDir, "STEP_CONTRACT_INPUT_FAILED", map[string]interface{}{"error": err.Error(), "completed_at": time.Now().UTC().Format(time.RFC3339)})
		stepStatus["phase"] = "failed"
		stepStatus["completed_at"] = time.Now().UTC().Format(time.RFC3339)
		stepStatus["error"] = map[string]interface{}{"code": "STEP_INPUT_CONTRACT_VIOLATION", "message": err.Error(), "retryable": false}
		_ = appendEvent(eventsPath, map[string]interface{}{"type": "step.failed", "step_id": stepID, "error": stepStatus["error"], "time": time.Now().UTC().Format(time.RFC3339)})
		if stepFunc != nil {
			stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "failed", Error: err.Error()})
		}
		return err
	}
	maxAttempts, delay := parseStepRetry(step)
	appendStepTrace(stepDir, "PROVIDER_RESOLVED", map[string]interface{}{"provider": provider.Name(), "max_attempts": maxAttempts, "delay_ms": int(delay / time.Millisecond)})
	if stepFunc != nil {
		stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "provider_resolved", Provider: provider.Name(), Reason: fmt.Sprintf("max_attempts=%d delay_ms=%d", maxAttempts, int(delay/time.Millisecond))})
	}
	var result ProviderResult
	var invokeErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		appendStepTrace(stepDir, "ATTEMPT_START", map[string]interface{}{"attempt": attempt, "at": time.Now().UTC().Format(time.RFC3339)})
		if stepFunc != nil {
			stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "attempt_start", Provider: provider.Name(), Reason: fmt.Sprintf("attempt=%d", attempt)})
		}
		result, invokeErr = provider.Invoke(ProviderContext{Capability: uses, StepID: stepID, RunDir: runDir, StepDir: stepDir, FactoryVars: factoryVars, ProviderConfig: binding.Config, Verbose: verbose}, with)
		persistAttempt(stepDir, attempt, result, invokeErr, verbose)
		if invokeErr == nil {
			appendStepTrace(stepDir, "ATTEMPT_OK", map[string]interface{}{"attempt": attempt})
			if stepFunc != nil {
				stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "attempt_ok", Provider: provider.Name(), Reason: fmt.Sprintf("attempt=%d", attempt)})
			}
			break
		}
		appendStepTrace(stepDir, "ATTEMPT_FAILED", map[string]interface{}{"attempt": attempt, "error": invokeErr.Error()})
		if stepFunc != nil {
			stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "attempt_failed", Provider: provider.Name(), Reason: fmt.Sprintf("attempt=%d", attempt), Error: invokeErr.Error()})
		}
		if attempt < maxAttempts && delay > 0 {
			time.Sleep(delay)
		}
	}
	if result.Outputs == nil {
		result.Outputs = map[string]interface{}{}
	}
	if result.Artifacts == nil {
		result.Artifacts = map[string]interface{}{}
	}
	stepStatus["attempts"] = maxAttempts
	_ = os.WriteFile(filepath.Join(stepDir, "logs.txt"), []byte(result.Logs), 0644)
	_ = writeJSONFile(filepath.Join(stepDir, "output.json"), result.Outputs)
	result.Artifacts = persistStepObservability(stepDir, result)
	stepStatus["provider"] = provider.Name()
	stepStatus["outputs"] = result.Outputs
	stepStatus["artifacts"] = result.Artifacts
	stepStatus["completed_at"] = time.Now().UTC().Format(time.RFC3339)
	if invokeErr != nil {
		appendStepTrace(stepDir, "STEP_FAILED", map[string]interface{}{"provider": provider.Name(), "error": invokeErr.Error(), "completed_at": time.Now().UTC().Format(time.RFC3339)})
		stepStatus["phase"] = "failed"
		stepStatus["error"] = providerInvokeError(uses, invokeErr, result.Outputs)
		_ = appendEvent(eventsPath, map[string]interface{}{"type": "step.failed", "step_id": stepID, "error": stepStatus["error"], "time": time.Now().UTC().Format(time.RFC3339)})
		if stepFunc != nil {
			stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "failed", Provider: provider.Name(), Duration: time.Since(stepStartTime), Error: invokeErr.Error()})
		}
		return invokeErr
	}
	if err := validateStepOutputContract(step, result.Outputs); err != nil {
		appendStepTrace(stepDir, "STEP_CONTRACT_OUTPUT_FAILED", map[string]interface{}{"provider": provider.Name(), "error": err.Error(), "completed_at": time.Now().UTC().Format(time.RFC3339)})
		stepStatus["phase"] = "failed"
		stepStatus["error"] = map[string]interface{}{"code": "STEP_OUTPUT_CONTRACT_VIOLATION", "message": err.Error(), "retryable": false}
		_ = appendEvent(eventsPath, map[string]interface{}{"type": "step.failed", "step_id": stepID, "error": stepStatus["error"], "time": time.Now().UTC().Format(time.RFC3339)})
		if stepFunc != nil {
			stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "failed", Provider: provider.Name(), Duration: time.Since(stepStartTime), Error: err.Error()})
		}
		return err
	}
	appendStepTrace(stepDir, "STEP_SUCCEEDED", map[string]interface{}{"provider": provider.Name(), "completed_at": time.Now().UTC().Format(time.RFC3339), "output_keys": sortedMapKeys(result.Outputs), "artifact_keys": sortedMapKeys(result.Artifacts)})
	stepStatus["phase"] = "succeeded"
	stepStatus["error"] = nil
	if stepFunc != nil {
		stepFunc(StepEvent{StepID: stepID, Uses: uses, Phase: "succeeded", Provider: provider.Name(), Duration: time.Since(stepStartTime), Outputs: result.Outputs})
	}
	return appendEvent(eventsPath, map[string]interface{}{"type": "step.completed", "step_id": stepID, "outputs": result.Outputs, "time": time.Now().UTC().Format(time.RFC3339)})
}

func persistStepObservability(stepDir string, result ProviderResult) map[string]interface{} {
	artifacts := result.Artifacts
	if artifacts == nil {
		artifacts = map[string]interface{}{}
	}
	providerLogsPath := filepath.Join(stepDir, "provider_logs.txt")
	if err := os.WriteFile(providerLogsPath, []byte(result.Logs), 0644); err == nil {
		if _, ok := artifacts["provider_logs"]; !ok {
			artifacts["provider_logs"] = map[string]interface{}{"path": providerLogsPath}
		}
	}
	if stdout, ok := result.Outputs["stdout"].(string); ok {
		stdoutPath := filepath.Join(stepDir, "provider_stdout.txt")
		if err := os.WriteFile(stdoutPath, []byte(stdout), 0644); err == nil {
			if _, exists := artifacts["provider_stdout"]; !exists {
				artifacts["provider_stdout"] = map[string]interface{}{"path": stdoutPath}
			}
		}
	}
	if stderr, ok := result.Outputs["stderr"].(string); ok {
		stderrPath := filepath.Join(stepDir, "provider_stderr.txt")
		if err := os.WriteFile(stderrPath, []byte(stderr), 0644); err == nil {
			if _, exists := artifacts["provider_stderr"]; !exists {
				artifacts["provider_stderr"] = map[string]interface{}{"path": stderrPath}
			}
		}
	}
	if body, ok := result.Outputs["body"].(string); ok {
		bodyPath := filepath.Join(stepDir, "output.body.txt")
		if err := os.WriteFile(bodyPath, []byte(body), 0644); err == nil {
			if _, exists := artifacts["output_body"]; !exists {
				artifacts["output_body"] = map[string]interface{}{"path": bodyPath}
			}
		}
	}
	if summary, ok := result.Outputs["summary"].(string); ok {
		summaryPath := filepath.Join(stepDir, "output.summary.txt")
		if err := os.WriteFile(summaryPath, []byte(summary), 0644); err == nil {
			if _, exists := artifacts["output_summary"]; !exists {
				artifacts["output_summary"] = map[string]interface{}{"path": summaryPath}
			}
		}
	}
	return artifacts
}

func persistAttempt(stepDir string, attempt int, result ProviderResult, invokeErr error, verbose bool) {
	if !verbose {
		return
	}
	attemptDir := filepath.Join(stepDir, "attempts", fmt.Sprintf("%02d", attempt))
	_ = os.MkdirAll(attemptDir, 0755)
	_ = writeJSONFile(filepath.Join(attemptDir, "provider_outputs.json"), result.Outputs)
	_ = writeJSONFile(filepath.Join(attemptDir, "provider_artifacts.json"), result.Artifacts)
	_ = os.WriteFile(filepath.Join(attemptDir, "provider_logs.txt"), []byte(result.Logs), 0644)
	errMsg := ""
	if invokeErr != nil {
		errMsg = invokeErr.Error()
	}
	_ = writeJSONFile(filepath.Join(attemptDir, "attempt_meta.json"), map[string]interface{}{"attempt": attempt, "error": errMsg})
}

func appendStepTrace(stepDir, phase string, details map[string]interface{}) {
	entry := map[string]interface{}{
		"phase": phase,
		"time":  time.Now().UTC().Format(time.RFC3339),
	}
	for k, v := range details {
		entry[k] = v
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(stepDir, "trace.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

func sortedMapKeys(m map[string]interface{}) []string {
	if len(m) == 0 {
		return []string{}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func parseStepRetry(step map[string]interface{}) (int, time.Duration) {
	retry, _ := step["retry"].(map[string]interface{})
	if retry == nil {
		return 1, 0
	}
	maxAttempts := intFromValue(retry["max_attempts"], 1)
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	delayMs := intFromValue(retry["delay_ms"], 0)
	if delayMs < 0 {
		delayMs = 0
	}
	return maxAttempts, time.Duration(delayMs) * time.Millisecond
}

func intFromValue(value interface{}, fallback int) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return fallback
	}
}

func extractFactoryVars(factory map[string]interface{}) map[string]interface{} {
	if factory == nil {
		return nil
	}
	spec, _ := factory["spec"].(map[string]interface{})
	vars, _ := spec["vars"].(map[string]interface{})
	return vars
}

func providerBindings(factory map[string]interface{}) map[string]ProviderBinding {
	if factory == nil {
		return nil
	}
	spec, _ := factory["spec"].(map[string]interface{})
	providers, _ := spec["providers"].(map[string]interface{})
	bindings := map[string]ProviderBinding{}
	for capability, raw := range providers {
		binding, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		provider, _ := binding["provider"].(string)
		if provider == "" {
			continue
		}
		config, _ := binding["config"].(map[string]interface{})
		bindings[capability] = ProviderBinding{Provider: provider, Config: config}
	}
	return bindings
}

type ProviderResolutionError struct {
	Code       string
	Message    string
	Capability string
}

func (e *ProviderResolutionError) Error() string {
	switch e.Code {
	case "MISSING_PROVIDER_BINDING":
		return fmt.Sprintf("%s - add a provider binding in your factory for this capability (e.g. \"providers\": {\"%s\": {\"provider\": \"...\"}})", e.Message, e.Capability)
	case "UNSUPPORTED_CAPABILITY":
		return fmt.Sprintf("%s - no provider is registered for this capability. Register a provider or add a provider file to the providers/ directory.", e.Message)
	case "UNSUPPORTED_PROVIDER":
		return fmt.Sprintf("%s - the named provider is registered but does not declare support for this capability. Check your provider implements list.", e.Message)
	default:
		return e.Message
	}
}

func providerError(err error) map[string]interface{} {
	code := "PROVIDER_RESOLUTION_FAILED"
	if providerErr, ok := err.(*ProviderResolutionError); ok {
		code = providerErr.Code
	}
	return map[string]interface{}{"code": code, "message": err.Error(), "retryable": false}
}

func providerInvokeError(capability string, err error, outputs map[string]interface{}) map[string]interface{} {
	code := "PROVIDER_INVOCATION_FAILED"
	if capability == "shell.exec" {
		code = "SHELL_COMMAND_FAILED"
	}
	details := map[string]interface{}{}
	if exitCode, ok := outputs["exit_code"]; ok {
		details["exit_code"] = exitCode
	}
	return map[string]interface{}{"code": code, "message": err.Error(), "details": details, "retryable": false}
}

func materializeRunOutput(blueprint, run map[string]interface{}) (map[string]interface{}, error) {
	spec, _ := blueprint["spec"].(map[string]interface{})
	outputContract, _ := spec["output"].(map[string]interface{})
	values, _ := outputContract["values"].(map[string]interface{})
	if values == nil {
		values = map[string]interface{}{}
	}
	interpolated, err := InterpolateValue(values, expressionContext(run))
	if err != nil {
		return nil, err
	}
	output, ok := interpolated.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("output values must materialize to an object")
	}
	if err := validateRunOutput(blueprint, output); err != nil {
		return nil, err
	}
	return output, nil
}

func validateRunOutput(blueprint map[string]interface{}, output map[string]interface{}) error {
	spec, _ := blueprint["spec"].(map[string]interface{})
	outputContract, _ := spec["output"].(map[string]interface{})
	schemaObject, _ := outputContract["schema"].(map[string]interface{})
	if schemaObject == nil {
		schemaObject = millwright.EmptyObjectSchema()
	}
	if err := validateJSONSchema("memory://mw/output.schema.json", schemaObject, output); err != nil {
		return fmt.Errorf("output validation failed: %s", formatSchemaError(err))
	}
	return nil
}

func validateStepInputContract(step map[string]interface{}, input map[string]interface{}) error {
	contract, _ := step["contract"].(map[string]interface{})
	if contract == nil {
		return nil
	}
	in, _ := contract["input"].(map[string]interface{})
	if in == nil {
		return nil
	}
	schemaObject, _ := in["schema"].(map[string]interface{})
	if schemaObject == nil {
		return nil
	}
	if input == nil {
		input = map[string]interface{}{}
	}
	if err := validateJSONSchema("memory://mw/step-input.schema.json", schemaObject, input); err != nil {
		return fmt.Errorf("step input contract validation failed: %s", formatSchemaError(err))
	}
	return nil
}

func validateStepOutputContract(step map[string]interface{}, output map[string]interface{}) error {
	contract, _ := step["contract"].(map[string]interface{})
	if contract == nil {
		return nil
	}
	out, _ := contract["output"].(map[string]interface{})
	if out == nil {
		return nil
	}
	schemaObject, _ := out["schema"].(map[string]interface{})
	if schemaObject == nil {
		return nil
	}
	if output == nil {
		output = map[string]interface{}{}
	}
	if err := validateJSONSchema("memory://mw/step-output.schema.json", schemaObject, output); err != nil {
		return fmt.Errorf("step output contract validation failed: %s", formatSchemaError(err))
	}
	return nil
}

func validateJSONSchema(resource string, schemaObject map[string]interface{}, value interface{}) error {
	schemaBytes, err := json.Marshal(schemaObject)
	if err != nil {
		return err
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(resource, bytes.NewReader(schemaBytes)); err != nil {
		return err
	}
	schema, err := compiler.Compile(resource)
	if err != nil {
		return fmt.Errorf("compile schema: %w", err)
	}
	return schema.Validate(value)
}

func executeForEachStep(step, run map[string]interface{}, runDir, eventsPath string, bindings map[string]ProviderBinding, registry ProviderRegistry, factoryVars map[string]interface{}, policy RunPolicy, stepFunc StepFunc, verbose bool) error {
	stepID := millwright.StepString(step, "id")
	alias, _ := step["as"].(string)
	if strings.TrimSpace(alias) == "" {
		alias = "item"
	}
	expr, _ := step["for_each"].(string)
	items, err := resolveForEachItems(expr, expressionContextWithVars(run, factoryVars))
	if err != nil {
		return err
	}
	rawDo, _ := step["do"].([]interface{})
	if len(rawDo) == 0 {
		return fmt.Errorf("step %q for_each must include non-empty do", stepID)
	}
	for i, item := range items {
		itemContext := expressionContextWithVars(run, factoryVars)
		itemContext[alias] = item
		itemContext["index"] = i
		for j, rawChild := range rawDo {
			child, ok := rawChild.(map[string]interface{})
			if !ok {
				return fmt.Errorf("step %q do[%d] must be an object", stepID, j)
			}
			childCopy := cloneMap(child)
			childID := millwright.StepString(childCopy, "id")
			childCopy["id"] = fmt.Sprintf("%s_%d_%s", stepID, i, childID)
			if with, ok := childCopy["with"]; ok {
				interpolated, ierr := InterpolateValue(with, itemContext)
				if ierr != nil {
					return ierr
				}
				childCopy["with"] = interpolated
			}
			if err := executeStep(childCopy, run, runDir, eventsPath, bindings, registry, factoryVars, policy, stepFunc, verbose); err != nil {
				return err
			}
		}
	}
	return nil
}

func executeWhileStep(step, run map[string]interface{}, runDir, eventsPath string, bindings map[string]ProviderBinding, registry ProviderRegistry, factoryVars map[string]interface{}, policy RunPolicy, stepFunc StepFunc, verbose bool) error {
	stepID := millwright.StepString(step, "id")
	rawCond, _ := step["while"].(string)
	if strings.TrimSpace(rawCond) == "" {
		return fmt.Errorf("step %q while must be a non-empty expression", stepID)
	}
	maxIterations := intFromValue(step["max_iterations"], 0)
	if maxIterations < 1 {
		return fmt.Errorf("step %q max_iterations must be >= 1", stepID)
	}
	rawDo, _ := step["do"].([]interface{})
	if len(rawDo) == 0 {
		return fmt.Errorf("step %q while must include non-empty do", stepID)
	}
	loopCtx := map[string]interface{}{"iteration": 0, "last": map[string]interface{}{}}
	for i := 0; i < maxIterations; i++ {
		loopCtx["iteration"] = i
		shouldContinue, err := EvaluatePredicate(rawCond, expressionContextWithVarsAndExtra(run, factoryVars, map[string]interface{}{"loop": loopCtx}))
		if err != nil {
			code := "CONDITION_EVALUATION_FAILED"
			if strings.Contains(err.Error(), "did not resolve to a boolean") {
				code = "CONDITION_NOT_BOOLEAN"
			}
			steps := run["status"].(map[string]interface{})["steps"].(map[string]interface{})
			steps[stepID] = map[string]interface{}{
				"phase":        "failed",
				"completed_at": time.Now().UTC().Format(time.RFC3339),
				"outputs":      map[string]interface{}{},
				"artifacts":    map[string]interface{}{},
				"error":        map[string]interface{}{"code": code, "message": err.Error(), "retryable": false},
			}
			return err
		}
		if !shouldContinue {
			return nil
		}
		last := map[string]interface{}{}
		for j, rawChild := range rawDo {
			child, ok := rawChild.(map[string]interface{})
			if !ok {
				return fmt.Errorf("step %q do[%d] must be an object", stepID, j)
			}
			childCopy := cloneMap(child)
			childID := millwright.StepString(childCopy, "id")
			childRunID := fmt.Sprintf("%s_%d_%s", stepID, i, childID)
			childCopy["id"] = childRunID
			if with, ok := childCopy["with"]; ok {
				interpolated, ierr := InterpolateValue(with, expressionContextWithVarsAndExtra(run, factoryVars, map[string]interface{}{"loop": loopCtx}))
				if ierr != nil {
					return ierr
				}
				childCopy["with"] = interpolated
			}
			if err := executeStep(childCopy, run, runDir, eventsPath, bindings, registry, factoryVars, policy, stepFunc, verbose); err != nil {
				return err
			}
			steps := run["status"].(map[string]interface{})["steps"].(map[string]interface{})
			if childStatus, ok := steps[childRunID].(map[string]interface{}); ok {
				last[childID] = map[string]interface{}{
					"phase":     childStatus["phase"],
					"outputs":   childStatus["outputs"],
					"artifacts": childStatus["artifacts"],
				}
			}
		}
		loopCtx["last"] = last
	}
	steps := run["status"].(map[string]interface{})["steps"].(map[string]interface{})
	err := fmt.Errorf("step %q exceeded max_iterations=%d", stepID, maxIterations)
	steps[stepID] = map[string]interface{}{
		"phase":        "failed",
		"completed_at": time.Now().UTC().Format(time.RFC3339),
		"outputs":      map[string]interface{}{},
		"artifacts":    map[string]interface{}{},
		"error":        map[string]interface{}{"code": "LOOP_MAX_ITERATIONS_EXCEEDED", "message": err.Error(), "retryable": false},
	}
	_ = appendEvent(eventsPath, map[string]interface{}{"type": "step.failed", "step_id": stepID, "error": steps[stepID].(map[string]interface{})["error"], "time": time.Now().UTC().Format(time.RFC3339)})
	return err
}

func interpolateStep(step, run map[string]interface{}, factoryVars map[string]interface{}) (map[string]interface{}, error) {
	out := make(map[string]interface{}, len(step))
	for key, value := range step {
		out[key] = value
	}
	if with, ok := step["with"]; ok {
		interpolated, err := InterpolateValue(with, expressionContextWithVars(run, factoryVars))
		if err != nil {
			return nil, err
		}
		out["with"] = interpolated
	}
	return out, nil
}

func writeRunManifest(runDir string, run map[string]interface{}) error {
	status, _ := run["status"].(map[string]interface{})
	steps, _ := status["steps"].(map[string]interface{})
	stepsManifest := map[string]interface{}{}
	for stepID, raw := range steps {
		stepStatus, _ := raw.(map[string]interface{})
		stepsManifest[stepID] = map[string]interface{}{
			"phase": stepStatus["phase"],
			"files": map[string]interface{}{
				"dir":                 filepath.Join(runDir, "steps", stepID),
				"input_resolved_json": filepath.Join(runDir, "steps", stepID, "input.resolved.json"),
				"output_json":         filepath.Join(runDir, "steps", stepID, "output.json"),
				"logs_txt":            filepath.Join(runDir, "steps", stepID, "logs.txt"),
				"trace_log":           filepath.Join(runDir, "steps", stepID, "trace.log"),
				"provider_stdout_txt": filepath.Join(runDir, "steps", stepID, "provider_stdout.txt"),
				"provider_stderr_txt": filepath.Join(runDir, "steps", stepID, "provider_stderr.txt"),
				"output_body_txt":     filepath.Join(runDir, "steps", stepID, "output.body.txt"),
			},
		}
	}
	manifest := map[string]interface{}{
		"run_dir": runDir,
		"run_files": map[string]interface{}{
			"run_json":        filepath.Join(runDir, "run.json"),
			"invocation_json": filepath.Join(runDir, "invocation.json"),
			"output_json":     filepath.Join(runDir, "output.json"),
			"events_jsonl":    filepath.Join(runDir, "events.jsonl"),
		},
		"step_files": stepsManifest,
	}
	return writeJSONFile(filepath.Join(runDir, "run.manifest.json"), manifest)
}

func writeInitialEvents(path string, now time.Time, invocationID, runID string) error {
	events := []map[string]interface{}{
		{
			"type":          "invocation.created",
			"invocation_id": invocationID,
			"trigger": map[string]interface{}{
				"type":   "manual",
				"source": "cli",
			},
			"time": now.Format(time.RFC3339),
		},
		{
			"type":   "run.created",
			"run_id": runID,
			"time":   now.Format(time.RFC3339),
		},
	}
	for _, event := range events {
		if err := appendEvent(path, event); err != nil {
			return err
		}
	}
	return nil
}

func appendEvent(path string, event map[string]interface{}) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := file.Write(append(data, '\n')); err != nil {
		return err
	}
	return nil
}
