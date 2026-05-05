package execution

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type LintIssue struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

type LintResult struct {
	Target   string      `json:"target"`
	Warnings []LintIssue `json:"warnings"`
	Errors   []LintIssue `json:"errors"`
}

func Lint(path string) (LintResult, error) {
	target, err := resolveLintTarget(path)
	if err != nil {
		return LintResult{}, err
	}
	artifact, err := millwright.LoadArtifact(target)
	if err != nil {
		return LintResult{}, err
	}
	artifact = millwright.NormalizeArtifact(artifact)
	if err := millwright.ValidateArtifact(artifact); err != nil {
		return LintResult{}, err
	}
	kind, err := millwright.Kind(artifact)
	if err != nil {
		return LintResult{}, err
	}
	result := LintResult{Target: target, Warnings: []LintIssue{}, Errors: []LintIssue{}}

	switch kind {
	case "Factory":
		factory := artifact
		blueprintPath, err := resolveFactoryBlueprintRef(target, factory)
		if err != nil {
			return LintResult{}, err
		}
		blueprint, err := millwright.LoadArtifact(blueprintPath)
		if err != nil {
			return LintResult{}, err
		}
		blueprint = millwright.NormalizeArtifact(blueprint)
		if err := millwright.ValidateArtifact(blueprint); err != nil {
			return LintResult{}, err
		}
		lintFactory(factory, &result)
		lintFactoryBindings(factory, blueprint, &result)
		lintBlueprint(blueprint, &result)
	case "Blueprint":
		lintBlueprint(artifact, &result)
	default:
		return LintResult{}, fmt.Errorf("lint expects a Blueprint, Factory, or directory target")
	}
	return result, nil
}

func resolveLintTarget(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return path, nil
	}
	factoryPath := filepath.Join(path, "factory.mw.json")
	if info, err := os.Stat(factoryPath); err == nil && !info.IsDir() {
		return factoryPath, nil
	}
	blueprintPath := filepath.Join(path, "blueprint.mw.json")
	if info, err := os.Stat(blueprintPath); err == nil && !info.IsDir() {
		return blueprintPath, nil
	}
	return "", fmt.Errorf("lint directory target must contain factory.mw.json or blueprint.mw.json: %s", path)
}

func lintFactory(factory map[string]interface{}, result *LintResult) {
	spec, _ := factory["spec"].(map[string]interface{})
	runtime, _ := spec["runtime"].(map[string]interface{})
	target, _ := runtime["target"].(string)
	policy := extractRunPolicy(factory)
	if strings.EqualFold(target, "local") && !policy.ReadOnly {
		result.Warnings = append(result.Warnings, LintIssue{Code: "LOCAL_NOT_READ_ONLY", Message: "factory runtime.target=local without policy.read_only=true", Suggestion: "set spec.policy.read_only=true for safer dogfooding"})
	}
	providers, _ := spec["providers"].(map[string]interface{})
	for capability := range providers {
		if capabilityIsWrite(capability, policy) && !policy.ReadOnly {
			result.Errors = append(result.Errors, LintIssue{Code: "WRITE_CAPABILITY_WITHOUT_READ_ONLY", Message: fmt.Sprintf("write-capable capability bound while factory is not read-only: %s", capability), Suggestion: "set spec.policy.read_only=true or remove write capability during dry runs"})
		}
	}
}

func lintFactoryBindings(factory, blueprint map[string]interface{}, result *LintResult) {
	factorySpec, _ := factory["spec"].(map[string]interface{})
	providers, _ := factorySpec["providers"].(map[string]interface{})
	blueprintSpec, _ := blueprint["spec"].(map[string]interface{})
	requires, _ := blueprintSpec["requires"].(map[string]interface{})
	caps, _ := requires["capabilities"].([]interface{})
	for _, raw := range caps {
		capability, _ := raw.(string)
		if strings.TrimSpace(capability) == "" {
			continue
		}
		if _, ok := providers[capability]; !ok {
			result.Errors = append(result.Errors, LintIssue{Code: "MISSING_PROVIDER_BINDING", Message: fmt.Sprintf("missing provider binding for required capability: %s", capability), Suggestion: "add spec.providers.<capability>.provider in factory"})
		}
	}
}

func lintBlueprint(blueprint map[string]interface{}, result *LintResult) {
	spec, _ := blueprint["spec"].(map[string]interface{})
	workflow, _ := spec["workflow"].([]interface{})
	steps := collectSteps(workflow)
	requiresCaps := map[string]bool{}
	requires, _ := spec["requires"].(map[string]interface{})
	requiresList, _ := requires["capabilities"].([]interface{})
	for _, raw := range requiresList {
		cap, _ := raw.(string)
		if strings.TrimSpace(cap) != "" {
			requiresCaps[cap] = true
		}
	}

	for _, step := range steps {
		stepID := millwright.StepString(step, "id")
		uses := millwright.StepString(step, "uses")
		if uses == "" {
			continue
		}
		if uses != "shell.exec" {
			maxAttempts, _ := parseStepRetry(step)
			if maxAttempts < 2 {
				result.Warnings = append(result.Warnings, LintIssue{Code: "MISSING_RETRY", Message: fmt.Sprintf("step %q (%s) has no retry.max_attempts>=2", stepID, uses), Suggestion: "add retry.max_attempts (for example 2) to improve resilience"})
			}
			if len(requiresCaps) > 0 && !requiresCaps[uses] {
				result.Warnings = append(result.Warnings, LintIssue{Code: "CAPABILITY_NOT_DECLARED_IN_REQUIRES", Message: fmt.Sprintf("step %q uses capability %q not declared in spec.requires.capabilities", stepID, uses), Suggestion: "add the capability to spec.requires.capabilities for clearer factory binding contracts"})
			}
		}
		if capabilityLooksWrite(uses) {
			ifExpr := millwright.StepString(step, "if")
			if strings.TrimSpace(ifExpr) == "" {
				result.Warnings = append(result.Warnings, LintIssue{Code: "WRITE_STEP_NOT_GATED", Message: fmt.Sprintf("write-capable step %q (%s) has no if gate", stepID, uses), Suggestion: "add an explicit if gate (for example dry_run / allow_write checks)"})
			}
		}
		with, _ := step["with"].(map[string]interface{})
		if referencesLargePayload(with) {
			result.Warnings = append(result.Warnings, LintIssue{Code: "LARGE_PAYLOAD_CONTEXT", Message: fmt.Sprintf("step %q may pass large payloads (diff/issues_json) directly", stepID), Suggestion: "truncate or bound diff/issues_json fields before agent steps"})
		}
	}
}

func capabilityLooksWrite(capability string) bool {
	c := strings.ToLower(capability)
	if c == "" {
		return false
	}
	writeMarkers := []string{".create", ".write", ".update", ".delete", ".post", ".merge", ".apply", ".comment"}
	for _, marker := range writeMarkers {
		if strings.Contains(c, marker) {
			return true
		}
	}
	return false
}

func collectSteps(workflow []interface{}) []map[string]interface{} {
	out := []map[string]interface{}{}
	for _, raw := range workflow {
		step, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		out = append(out, step)
		if doSteps, ok := step["do"].([]interface{}); ok {
			out = append(out, collectSteps(doSteps)...)
		}
	}
	return out
}

func referencesLargePayload(with map[string]interface{}) bool {
	if with == nil {
		return false
	}
	var scan func(interface{}) bool
	scan = func(v interface{}) bool {
		switch x := v.(type) {
		case string:
			s := strings.ToLower(x)
			hasDiffExpr := strings.Contains(s, ".diff") && !strings.Contains(s, ".diff_")
			return strings.Contains(s, "${") && (hasDiffExpr || strings.Contains(s, "issues_json"))
		case map[string]interface{}:
			for _, vv := range x {
				if scan(vv) {
					return true
				}
			}
		case []interface{}:
			for _, vv := range x {
				if scan(vv) {
					return true
				}
			}
		}
		return false
	}
	return scan(with)
}
