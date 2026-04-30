package orc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type CommandProvider struct {
	name       string
	implements map[string]bool
	command    string
	args       []string
	cwd        string
	env        map[string]string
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
	artifact, err := LoadArtifact(path)
	if err != nil {
		return nil, err
	}
	artifact = NormalizeArtifact(artifact)
	if err := ValidateArtifact(artifact); err != nil {
		return nil, err
	}
	kind, err := Kind(artifact)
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
	name := metadataString(artifact, "name", "")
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
	return &CommandProvider{name: name, implements: implements, command: command, args: args, cwd: cwd, env: env}, nil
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
	cmd := exec.Command(p.command, p.args...)
	if p.cwd != "" {
		cmd.Dir = p.cwd
	}
	cmd.Env = os.Environ()
	for key, value := range p.env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	cmd.Stdin = bytes.NewReader(requestData)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()

	result := ProviderResult{}
	if strings.TrimSpace(stdout.String()) != "" {
		if parseErr := json.Unmarshal(stdout.Bytes(), &result); parseErr != nil {
			if err != nil {
				return ProviderResult{Outputs: map[string]interface{}{"exit_code": commandExitCode(err)}, Logs: stderr.String()}, fmt.Errorf("command provider %s failed and emitted invalid JSON: %w", p.name, parseErr)
			}
			return ProviderResult{Logs: stderr.String()}, fmt.Errorf("command provider %s emitted invalid JSON: %w", p.name, parseErr)
		}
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
	if err != nil {
		result.Outputs["exit_code"] = commandExitCode(err)
		return result, fmt.Errorf("command provider %s failed: %w", p.name, err)
	}
	return result, nil
}
