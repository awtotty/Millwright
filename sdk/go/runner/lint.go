package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type LintResult struct {
	Target   string
	Warnings []string
	Errors   []string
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
	result := LintResult{Target: target}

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
		result.Warnings = append(result.Warnings, "factory runtime.target=local without policy.read_only=true; consider read-only default during dogfooding")
	}
	providers, _ := spec["providers"].(map[string]interface{})
	for capability := range providers {
		if capabilityIsWrite(capability, policy) && !policy.ReadOnly {
			result.Warnings = append(result.Warnings, fmt.Sprintf("write-capable capability bound while factory is not read-only: %s", capability))
		}
	}
}

func lintBlueprint(blueprint map[string]interface{}, result *LintResult) {
	spec, _ := blueprint["spec"].(map[string]interface{})
	workflow, _ := spec["workflow"].([]interface{})
	steps := collectSteps(workflow)
	for _, step := range steps {
		stepID := millwright.StepString(step, "id")
		uses := millwright.StepString(step, "uses")
		if uses == "" {
			continue
		}
		if uses != "shell.exec" {
			maxAttempts, _ := parseStepRetry(step)
			if maxAttempts < 2 {
				result.Warnings = append(result.Warnings, fmt.Sprintf("step %q (%s) has no retry.max_attempts>=2; external capabilities are often flaky", stepID, uses))
			}
		}
		with, _ := step["with"].(map[string]interface{})
		if referencesLargePayload(with) {
			result.Warnings = append(result.Warnings, fmt.Sprintf("step %q may pass large payloads (diff/issues_json) directly; consider truncation/bounding fields", stepID))
		}
	}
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
