package execution

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Provider interface {
	Name() string
	Supports(capability string) bool
	Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error)
}

type ProviderContext struct {
	Capability     string
	StepID         string
	RunDir         string
	StepDir        string
	FactoryVars    map[string]interface{}
	ProviderConfig map[string]interface{}
	Verbose        bool
}

type ProviderResult struct {
	Outputs   map[string]interface{}
	Artifacts map[string]interface{}
	Logs      string
}

type ProviderBinding struct {
	Provider string
	Config   map[string]interface{}
}

type ProviderRegistry struct {
	providers map[string]Provider
}

func NewDefaultProviderRegistry() ProviderRegistry {
	registry := ProviderRegistry{providers: map[string]Provider{}}
	registry.Register(LocalShellProvider{})
	return registry
}

func (r ProviderRegistry) Register(provider Provider) {
	r.providers[provider.Name()] = provider
}

func (r ProviderRegistry) Has(providerName string) bool {
	return r.providers[providerName] != nil
}

func (r ProviderRegistry) RegisterIfAbsent(provider Provider) {
	if !r.Has(provider.Name()) {
		r.Register(provider)
	}
}

func (r ProviderRegistry) Resolve(capability string, bindings map[string]ProviderBinding) (Provider, ProviderBinding, error) {
	binding := ProviderBinding{}
	if bindings != nil {
		binding = bindings[capability]
		if binding.Provider == "" {
			return nil, ProviderBinding{}, &ProviderResolutionError{Code: "MISSING_PROVIDER_BINDING", Capability: capability, Message: fmt.Sprintf("missing provider binding for capability %s", capability)}
		}
	} else if capability == "shell.exec" {
		binding.Provider = "local-shell"
	}

	if binding.Provider == "" {
		return nil, ProviderBinding{}, &ProviderResolutionError{Code: "UNSUPPORTED_CAPABILITY", Capability: capability, Message: fmt.Sprintf("unsupported capability %s", capability)}
	}
	provider := r.providers[binding.Provider]
	if provider == nil {
		return nil, ProviderBinding{}, &ProviderResolutionError{Code: "UNSUPPORTED_PROVIDER", Capability: capability, Message: fmt.Sprintf("unsupported provider %s for capability %s", binding.Provider, capability)}
	}
	if !provider.Supports(capability) {
		return nil, ProviderBinding{}, &ProviderResolutionError{Code: "UNSUPPORTED_PROVIDER", Capability: capability, Message: fmt.Sprintf("provider %s does not support capability %s", binding.Provider, capability)}
	}
	return provider, binding, nil
}

type LocalShellProvider struct{}

func (LocalShellProvider) Name() string {
	return "local-shell"
}

func (LocalShellProvider) Supports(capability string) bool {
	return capability == "shell.exec"
}

func (LocalShellProvider) Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error) {
	command, _ := input["command"].(string)
	if strings.TrimSpace(command) == "" {
		return ProviderResult{
			Outputs: map[string]interface{}{"exit_code": 1, "stdout": "", "stderr": ""},
			Logs:    "",
		}, fmt.Errorf("shell.exec requires with.command")
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Env = append(os.Environ(), localShellEnv(ctx)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		exitCode = 1
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
	}
	outputs := map[string]interface{}{"stdout": stdout.String(), "stderr": stderr.String(), "exit_code": exitCode}
	if outputFile, _ := input["output_file"].(string); strings.TrimSpace(outputFile) != "" {
		fileOutputs, outputErr := readShellOutputFile(ctx, outputFile)
		if outputErr != nil && err == nil {
			err = outputErr
		}
		for key, value := range fileOutputs {
			outputs[key] = value
		}
	}
	return ProviderResult{Outputs: outputs, Artifacts: map[string]interface{}{}, Logs: stdout.String() + stderr.String()}, err
}

func localShellEnv(ctx ProviderContext) []string {
	env := []string{"MW_RUN_DIR=" + ctx.RunDir, "MW_STEP_DIR=" + ctx.StepDir}
	env = append(env, factoryVarsEnv(ctx.FactoryVars)...)
	return env
}

func readShellOutputFile(ctx ProviderContext, outputFile string) (map[string]interface{}, error) {
	path := outputFile
	if !filepath.IsAbs(path) {
		path = filepath.Join(ctx.StepDir, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read shell output_file %s: %w", outputFile, err)
	}
	var output interface{}
	if err := json.Unmarshal(data, &output); err != nil {
		return nil, fmt.Errorf("parse shell output_file %s: %w", outputFile, err)
	}
	obj, ok := output.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("shell output_file %s must contain a JSON object", outputFile)
	}
	return obj, nil
}

func factoryVarsEnv(vars map[string]interface{}) []string {
	if len(vars) == 0 {
		return nil
	}
	env := make([]string, 0, len(vars))
	for key, value := range vars {
		env = append(env, "MW_VAR_"+envKey(key)+"="+fmt.Sprint(value))
	}
	return env
}

func envKey(key string) string {
	var b strings.Builder
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r - 'a' + 'A')
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	return b.String()
}
