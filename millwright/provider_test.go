package millwright

import (
	"path/filepath"
	"testing"
)

func TestDefaultProviderRegistryResolvesImplicitLocalShell(t *testing.T) {
	registry := NewDefaultProviderRegistry()
	provider, _, err := registry.Resolve("shell.exec", nil)
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != "local-shell" {
		t.Fatalf("expected local-shell, got %s", provider.Name())
	}
}

func TestProviderRegistryRequiresFactoryBinding(t *testing.T) {
	registry := NewDefaultProviderRegistry()
	_, _, err := registry.Resolve("shell.exec", map[string]ProviderBinding{})
	if err == nil {
		t.Fatal("expected missing provider binding")
	}
	providerErr, ok := err.(*ProviderResolutionError)
	if !ok {
		t.Fatalf("expected ProviderResolutionError, got %T", err)
	}
	if providerErr.Code != "MISSING_PROVIDER_BINDING" {
		t.Fatalf("expected MISSING_PROVIDER_BINDING, got %s", providerErr.Code)
	}
}

func TestLocalShellProviderReceivesFactoryVars(t *testing.T) {
	provider := LocalShellProvider{}
	result, err := provider.Invoke(ProviderContext{FactoryVars: map[string]interface{}{"review_command": "hello"}}, map[string]interface{}{"command": "printf '%s' \"$MW_VAR_REVIEW_COMMAND\""})
	if err != nil {
		t.Fatal(err)
	}
	if result.Outputs["stdout"] != "hello" {
		t.Fatalf("expected factory var in env, got %#v", result.Outputs["stdout"])
	}
}

func TestLocalShellProviderExposesRunAndStepDirs(t *testing.T) {
	stepDir := t.TempDir()
	provider := LocalShellProvider{}
	result, err := provider.Invoke(ProviderContext{RunDir: "/tmp/mw-run", StepDir: stepDir}, map[string]interface{}{"command": "printf '%s|%s' \"$MW_RUN_DIR\" \"$MW_STEP_DIR\""})
	if err != nil {
		t.Fatal(err)
	}
	if result.Outputs["stdout"] != "/tmp/mw-run|"+stepDir {
		t.Fatalf("expected run and step dirs in env, got %#v", result.Outputs["stdout"])
	}
}

func TestLocalShellProviderReadsOutputFile(t *testing.T) {
	stepDir := t.TempDir()
	provider := LocalShellProvider{}
	result, err := provider.Invoke(ProviderContext{StepDir: stepDir}, map[string]interface{}{
		"command":     "printf '{\"message\":\"hello\",\"count\":2}' > \"$MW_STEP_DIR/output.json\"",
		"output_file": "output.json",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Outputs["message"] != "hello" {
		t.Fatalf("expected output file message, got %#v", result.Outputs["message"])
	}
	if result.Outputs["count"] != float64(2) {
		t.Fatalf("expected output file count, got %#v", result.Outputs["count"])
	}
	if result.Outputs["exit_code"] != 0 {
		t.Fatalf("expected exit_code 0, got %#v", result.Outputs["exit_code"])
	}
}

func TestLocalShellProviderRejectsNonObjectOutputFile(t *testing.T) {
	stepDir := t.TempDir()
	provider := LocalShellProvider{}
	_, err := provider.Invoke(ProviderContext{StepDir: stepDir}, map[string]interface{}{
		"command":     "printf '[]' > \"$MW_STEP_DIR/output.json\"",
		"output_file": filepath.Join(stepDir, "output.json"),
	})
	if err == nil {
		t.Fatal("expected non-object output_file to fail")
	}
}

func TestProviderRegistryRejectsUnsupportedProvider(t *testing.T) {
	registry := NewDefaultProviderRegistry()
	_, _, err := registry.Resolve("shell.exec", map[string]ProviderBinding{"shell.exec": {Provider: "bad-shell"}})
	if err == nil {
		t.Fatal("expected unsupported provider")
	}
	providerErr, ok := err.(*ProviderResolutionError)
	if !ok {
		t.Fatalf("expected ProviderResolutionError, got %T", err)
	}
	if providerErr.Code != "UNSUPPORTED_PROVIDER" {
		t.Fatalf("expected UNSUPPORTED_PROVIDER, got %s", providerErr.Code)
	}
}
