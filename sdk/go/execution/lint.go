package execution

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
	lintLoopSafety(workflow, result)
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

	stepByID := map[string]map[string]interface{}{}
	usesWorktreeAdd := false
	usesWorktreeRemove := false
	capabilityOutputRequired := loadCapabilityOutputRequired()
	for _, s := range steps {
		id := millwright.StepString(s, "id")
		if strings.TrimSpace(id) != "" {
			stepByID[id] = s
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
		if uses == "shell.exec" {
			if cmd, _ := with["command"].(string); strings.TrimSpace(cmd) != "" {
				lower := strings.ToLower(cmd)
				if strings.Contains(lower, "git worktree add") {
					usesWorktreeAdd = true
				}
				if strings.Contains(lower, "git worktree remove") {
					usesWorktreeRemove = true
				}
			}
		}
		if referencesLargePayload(with) {
			result.Warnings = append(result.Warnings, LintIssue{Code: "LARGE_PAYLOAD_CONTEXT", Message: fmt.Sprintf("step %q may pass large payloads (diff/issues_json) directly", stepID), Suggestion: "truncate or bound diff/issues_json fields before agent steps"})
		}
		if shouldRequireStepContract(uses) && !hasStepOutputContract(step) {
			result.Warnings = append(result.Warnings, LintIssue{Code: "MISSING_STEP_CONTRACT", Message: fmt.Sprintf("step %q (%s) has no typed step contract", stepID, uses), Suggestion: "add step.contract.output.schema (and optionally input.schema/errors)"})
		}
		if req := capabilityOutputRequired[uses]; len(req) > 0 {
			missing := missingContractRequiredFields(step, req)
			if len(missing) > 0 {
				result.Warnings = append(result.Warnings, LintIssue{Code: "CAPABILITY_OUTPUT_CONTRACT_MISMATCH", Message: fmt.Sprintf("step %q (%s) contract.output.schema.required missing capability-required fields: %s", stepID, uses, strings.Join(missing, ", ")), Suggestion: "align step.contract.output.schema.required with protocol/contracts/capabilities.json expectations"})
			}
		}
	}

	if usesWorktreeAdd && !usesWorktreeRemove {
		result.Warnings = append(result.Warnings, LintIssue{Code: "WORKTREE_WITHOUT_CLEANUP", Message: "workflow uses git worktree add without a matching git worktree remove cleanup step", Suggestion: "add a guaranteed cleanup step (or finalization pattern) that removes temporary worktrees"})
	}

	refs := collectStepOutputRefs(spec)
	for consumerID, producedStepIDs := range refs {
		for producedStepID := range producedStepIDs {
			producer, ok := stepByID[producedStepID]
			if !ok {
				continue
			}
			if !hasStepOutputContract(producer) {
				result.Warnings = append(result.Warnings, LintIssue{Code: "STEP_OUTPUT_REFERENCE_WITHOUT_CONTRACT", Message: fmt.Sprintf("step %q references outputs from step %q without a typed output contract", consumerID, producedStepID), Suggestion: fmt.Sprintf("add contract.output.schema to step %q", producedStepID)})
			}
		}
	}
}

func shouldRequireStepContract(uses string) bool {
	if strings.TrimSpace(uses) == "" {
		return false
	}
	if uses == "shell.exec" {
		return false
	}
	return true
}

func hasStepOutputContract(step map[string]interface{}) bool {
	contract, _ := step["contract"].(map[string]interface{})
	if contract == nil {
		return false
	}
	output, _ := contract["output"].(map[string]interface{})
	if output == nil {
		return false
	}
	schema, _ := output["schema"].(map[string]interface{})
	return schema != nil
}

func loadCapabilityOutputRequired() map[string][]string {
	out := map[string][]string{}
	path, err := millwright.FindRepoFile("protocol/contracts/capabilities.json")
	if err != nil {
		return out
	}
	artifact, err := millwright.LoadArtifact(path)
	if err != nil {
		return out
	}
	caps, _ := artifact["capabilities"].([]interface{})
	for _, raw := range caps {
		c, _ := raw.(map[string]interface{})
		name, _ := c["name"].(string)
		if strings.TrimSpace(name) == "" {
			continue
		}
		reqRaw, _ := c["output_required"].([]interface{})
		req := []string{}
		for _, v := range reqRaw {
			s, _ := v.(string)
			if strings.TrimSpace(s) != "" {
				req = append(req, s)
			}
		}
		if len(req) > 0 {
			out[name] = req
		}
	}
	return out
}

func missingContractRequiredFields(step map[string]interface{}, required []string) []string {
	contract, _ := step["contract"].(map[string]interface{})
	output, _ := contract["output"].(map[string]interface{})
	schema, _ := output["schema"].(map[string]interface{})
	reqRaw, _ := schema["required"].([]interface{})
	have := map[string]bool{}
	for _, v := range reqRaw {
		s, _ := v.(string)
		if strings.TrimSpace(s) != "" {
			have[s] = true
		}
	}
	missing := []string{}
	for _, r := range required {
		if !have[r] {
			missing = append(missing, r)
		}
	}
	return missing
}

func collectStepOutputRefs(spec map[string]interface{}) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	mark := func(consumerID, producerID string) {
		if strings.TrimSpace(consumerID) == "" || strings.TrimSpace(producerID) == "" {
			return
		}
		if out[consumerID] == nil {
			out[consumerID] = map[string]bool{}
		}
		out[consumerID][producerID] = true
	}
	re := regexp.MustCompile(`\$\{steps\.([a-zA-Z0-9_-]+)\.outputs\.`)

	var scanStrings func(v interface{}, consumerID string)
	scanStrings = func(v interface{}, consumerID string) {
		switch x := v.(type) {
		case string:
			matches := re.FindAllStringSubmatch(x, -1)
			for _, m := range matches {
				if len(m) > 1 {
					mark(consumerID, m[1])
				}
			}
		case map[string]interface{}:
			for _, vv := range x {
				scanStrings(vv, consumerID)
			}
		case []interface{}:
			for _, vv := range x {
				scanStrings(vv, consumerID)
			}
		}
	}

	workflow, _ := spec["workflow"].([]interface{})
	steps := collectSteps(workflow)
	for _, step := range steps {
		consumerID := millwright.StepString(step, "id")
		scanStrings(step, consumerID)
	}
	output, _ := spec["output"].(map[string]interface{})
	values, _ := output["values"].(map[string]interface{})
	scanStrings(values, "<run_output>")
	return out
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

func lintLoopSafety(workflow []interface{}, result *LintResult) {
	for _, raw := range workflow {
		step, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		stepID := millwright.StepString(step, "id")
		if whileExpr, _ := step["while"].(string); strings.TrimSpace(whileExpr) != "" {
			if strings.Contains(whileExpr, "steps.") {
				result.Warnings = append(result.Warnings, LintIssue{Code: "LOOP_CONDITION_USES_STEPS_REF", Message: fmt.Sprintf("loop step %q while condition references steps.* directly", stepID), Suggestion: "prefer loop.last.* references for bounded loop state"})
			}
			if strings.Contains(whileExpr, "(loop.") {
				result.Warnings = append(result.Warnings, LintIssue{Code: "LOOP_CONDITION_COMPLEX_EXPRESSION", Message: fmt.Sprintf("loop step %q while condition may be too complex for stable evaluation", stepID), Suggestion: "keep while predicates simple and avoid nested expression wrappers"})
			}
		}
		doSteps, _ := step["do"].([]interface{})
		if len(doSteps) > 0 {
			childIDs := map[string]bool{}
			for _, c := range doSteps {
				child, ok := c.(map[string]interface{})
				if !ok {
					continue
				}
				cid := millwright.StepString(child, "id")
				if strings.TrimSpace(cid) != "" {
					childIDs[cid] = true
				}
			}
			for _, c := range doSteps {
				child, ok := c.(map[string]interface{})
				if !ok {
					continue
				}
				if refs := referencedStepOutputsInValue(child); len(refs) > 0 {
					for _, ref := range refs {
						if childIDs[ref] {
							result.Warnings = append(result.Warnings, LintIssue{Code: "LOOP_CHILD_USES_STEPS_REF", Message: fmt.Sprintf("loop child step %q references sibling child outputs via steps.%s", millwright.StepString(child, "id"), ref), Suggestion: "use loop.last.<child-id>.outputs.* for prior-iteration state"})
						}
					}
				}
			}
			lintLoopSafety(doSteps, result)
		}
	}
}

func referencedStepOutputsInValue(v interface{}) []string {
	re := regexp.MustCompile(`\$\{steps\.([a-zA-Z0-9_-]+)\.outputs\.`)
	out := []string{}
	seen := map[string]bool{}
	var scan func(interface{})
	scan = func(x interface{}) {
		switch t := x.(type) {
		case string:
			matches := re.FindAllStringSubmatch(t, -1)
			for _, m := range matches {
				if len(m) > 1 && !seen[m[1]] {
					seen[m[1]] = true
					out = append(out, m[1])
				}
			}
		case map[string]interface{}:
			for _, vv := range t {
				scan(vv)
			}
		case []interface{}:
			for _, vv := range t {
				scan(vv)
			}
		}
	}
	scan(v)
	return out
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
