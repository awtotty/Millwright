package execution

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type CommandProvider struct {
	name       string
	implements map[string]bool
	command    string
	args       []string
	cwd        string
	env        map[string]string
	timeout    time.Duration
}

type CommandProviderRequest struct {
	Capability     string                 `json:"capability"`
	StepID         string                 `json:"step_id"`
	RunDir         string                 `json:"run_dir"`
	StepDir        string                 `json:"step_dir"`
	ProviderConfig map[string]interface{} `json:"provider_config,omitempty"`
	FactoryVars    map[string]interface{} `json:"factory_vars,omitempty"`
	Input          map[string]interface{} `json:"input,omitempty"`
}

func NewCommandProviderFromFile(path string) (Provider, error) {
	artifact, err := millwright.LoadArtifact(path)
	if err != nil {
		return nil, err
	}
	artifact = millwright.NormalizeArtifact(artifact)
	if err := millwright.ValidateArtifact(artifact); err != nil {
		return nil, err
	}
	kind, err := millwright.Kind(artifact)
	if err != nil {
		return nil, err
	}
	if kind != "Provider" {
		return nil, fmt.Errorf("expected Provider artifact, got %s", kind)
	}
	provider, err := commandProviderFromArtifact(artifact)
	if err != nil {
		return nil, err
	}
	provider.resolveRelativePaths(filepath.Dir(path))
	return provider, nil
}

func commandProviderFromArtifact(artifact map[string]interface{}) (*CommandProvider, error) {
	name := millwright.MetadataString(artifact, "name", "")
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("provider metadata.name is required")
	}
	spec, _ := artifact["spec"].(map[string]interface{})
	implementsRaw, _ := spec["implements"].([]interface{})
	implements := map[string]bool{}
	for _, raw := range implementsRaw {
		capability, _ := raw.(string)
		if strings.TrimSpace(capability) != "" {
			implements[capability] = true
		}
	}
	commandSpec, _ := spec["command"].(map[string]interface{})
	command, _ := commandSpec["command"].(string)
	if strings.TrimSpace(command) == "" {
		return nil, fmt.Errorf("provider %s requires spec.command.command", name)
	}
	args := stringSliceInput(commandSpec, "args")
	cwd, _ := commandSpec["cwd"].(string)
	env := map[string]string{}
	if rawEnv, ok := commandSpec["env"].(map[string]interface{}); ok {
		for key, value := range rawEnv {
			if str, ok := value.(string); ok {
				env[key] = str
			}
		}
	}
	timeout := durationInput(commandSpec, "timeout_seconds")
	return &CommandProvider{name: name, implements: implements, command: command, args: args, cwd: cwd, env: env, timeout: timeout}, nil
}

func (p *CommandProvider) resolveRelativePaths(baseDir string) {
	if p == nil {
		return
	}
	if p.command != "" && strings.ContainsRune(p.command, filepath.Separator) && !filepath.IsAbs(p.command) {
		p.command = filepath.Join(baseDir, p.command)
	}
	if p.cwd != "" && !filepath.IsAbs(p.cwd) {
		p.cwd = filepath.Join(baseDir, p.cwd)
	}
}

func (p *CommandProvider) Name() string { return p.name }

func (p *CommandProvider) Supports(capability string) bool { return p.implements[capability] }

func (p *CommandProvider) Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error) {
	request := CommandProviderRequest{
		Capability:     ctx.Capability,
		StepID:         ctx.StepID,
		RunDir:         ctx.RunDir,
		StepDir:        ctx.StepDir,
		ProviderConfig: ctx.ProviderConfig,
		FactoryVars:    ctx.FactoryVars,
		Input:          input,
	}
	requestData, err := json.Marshal(request)
	if err != nil {
		return ProviderResult{}, err
	}
	timeout := p.timeout
	if configuredTimeout := durationInput(ctx.ProviderConfig, "timeout_seconds"); configuredTimeout > 0 {
		timeout = configuredTimeout
	}
	invokeCtx := context.Background()
	cancel := func() {}
	if timeout > 0 {
		invokeCtx, cancel = context.WithTimeout(invokeCtx, timeout)
	}
	defer cancel()

	cmd := exec.CommandContext(invokeCtx, p.command, p.args...)

	// Working directory: provider artifact cwd, then factory config cwd overlay.
	cwd := p.cwd
	if configCwd, ok := stringInput(ctx.ProviderConfig, "cwd"); ok && configCwd != "" {
		cwd = configCwd
	}
	if cwd != "" && !filepath.IsAbs(cwd) {
		cwd = filepath.Join(ctx.RunDir, cwd)
	}
	if cwd != "" {
		cmd.Dir = cwd
	}

	// Environment: start with process env, overlay provider artifact env, then factory config env.
	cmd.Env = os.Environ()
	for key, value := range p.env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	if configEnv, ok := ctx.ProviderConfig["env"].(map[string]interface{}); ok {
		for key, value := range configEnv {
			if str, ok := value.(string); ok {
				cmd.Env = append(cmd.Env, key+"="+str)
			}
		}
	}
	cmd.Stdin = bytes.NewReader(requestData)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	timedOut := invokeCtx.Err() == context.DeadlineExceeded

	result := ProviderResult{}
	if strings.TrimSpace(stdout.String()) == "" {
		result = commandProviderErrorResult(ctx, stdout.String(), stderr.String(), err)
		if timedOut {
			result.Outputs["exit_code"] = 124
			return result, fmt.Errorf("command provider %s for capability %s timed out after %s", p.name, ctx.Capability, timeout)
		}
		if err != nil {
			return result, fmt.Errorf("command provider %s for capability %s failed before emitting JSON: %w", p.name, ctx.Capability, err)
		}
		return result, fmt.Errorf("command provider %s for capability %s emitted empty stdout; expected JSON provider result", p.name, ctx.Capability)
	}
	if parseErr := json.Unmarshal(stdout.Bytes(), &result); parseErr != nil {
		result = commandProviderErrorResult(ctx, stdout.String(), stderr.String(), err)
		if timedOut {
			result.Outputs["exit_code"] = 124
			return result, fmt.Errorf("command provider %s for capability %s timed out after %s and emitted invalid JSON: %w", p.name, ctx.Capability, timeout, parseErr)
		}
		if err != nil {
			return result, fmt.Errorf("command provider %s for capability %s failed and emitted invalid JSON: %w", p.name, ctx.Capability, parseErr)
		}
		return result, fmt.Errorf("command provider %s for capability %s emitted invalid JSON: %w", p.name, ctx.Capability, parseErr)
	}
	if result.Outputs == nil {
		result.Outputs = map[string]interface{}{}
	}
	if result.Artifacts == nil {
		result.Artifacts = map[string]interface{}{}
	}
	if stderr.String() != "" {
		if result.Logs != "" && !strings.HasSuffix(result.Logs, "\n") {
			result.Logs += "\n"
		}
		result.Logs += stderr.String()
	}
	if timedOut {
		result.Outputs["exit_code"] = 124
		addCommandProviderDiagnostics(ctx, &result, stdout.String(), stderr.String())
		return result, fmt.Errorf("command provider %s for capability %s timed out after %s", p.name, ctx.Capability, timeout)
	}
	if err != nil {
		result.Outputs["exit_code"] = commandExitCode(err)
		addCommandProviderDiagnostics(ctx, &result, stdout.String(), stderr.String())
		return result, fmt.Errorf("command provider %s for capability %s failed: %w", p.name, ctx.Capability, err)
	}
	if ctx.Verbose {
		addCommandProviderDiagnostics(ctx, &result, stdout.String(), stderr.String())
	}
	return result, nil
}

func commandProviderErrorResult(ctx ProviderContext, stdout, stderr string, err error) ProviderResult {
	outputs := map[string]interface{}{"stdout": stdout, "stderr": stderr, "exit_code": commandExitCode(err)}
	result := ProviderResult{Outputs: outputs, Artifacts: map[string]interface{}{}, Logs: stderr}
	addCommandProviderDiagnostics(ctx, &result, stdout, stderr)
	return result
}

func addCommandProviderDiagnostics(ctx ProviderContext, result *ProviderResult, stdout, stderr string) {
	if ctx.StepDir == "" || result == nil {
		return
	}
	if result.Artifacts == nil {
		result.Artifacts = map[string]interface{}{}
	}
	stdoutPath := filepath.Join(ctx.StepDir, "provider_stdout.txt")
	stderrPath := filepath.Join(ctx.StepDir, "provider_stderr.txt")
	if err := os.WriteFile(stdoutPath, []byte(stdout), 0644); err == nil {
		result.Artifacts["provider_stdout"] = map[string]interface{}{"path": stdoutPath}
	}
	if err := os.WriteFile(stderrPath, []byte(stderr), 0644); err == nil {
		result.Artifacts["provider_stderr"] = map[string]interface{}{"path": stderrPath}
	}
}
