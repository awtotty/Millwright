package orc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCommandProviderInvokeUsesJSONStdinStdout(t *testing.T) {
	dir := t.TempDir()
	reqPath := filepath.Join(dir, "request.json")
	scriptPath := filepath.Join(dir, "provider.sh")
	script := "#!/usr/bin/env sh\ncat > \"$1\"\nprintf '%s\\n' '{\"outputs\":{\"message\":\"from command\"},\"artifacts\":{},\"logs\":\"ok\"}'\n"
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	provider := &CommandProvider{
		name:       "command-test",
		implements: map[string]bool{"test.echo": true},
		command:    scriptPath,
		args:       []string{reqPath},
	}
	result, err := provider.Invoke(ProviderContext{
		Capability:     "test.echo",
		StepID:         "echo",
		RunDir:         "/tmp/run",
		StepDir:        "/tmp/run/steps/echo",
		ProviderConfig: map[string]interface{}{"prefix": "configured"},
		FactoryVars:    map[string]interface{}{"name": "orc"},
	}, map[string]interface{}{"message": "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Outputs["message"] != "from command" {
		t.Fatalf("unexpected outputs: %#v", result.Outputs)
	}
	requestData, err := os.ReadFile(reqPath)
	if err != nil {
		t.Fatal(err)
	}
	request := string(requestData)
	for _, want := range []string{"\"capability\":\"test.echo\"", "\"step_id\":\"echo\"", "\"provider_config\":", "\"prefix\":\"configured\"", "\"input\":", "\"message\":\"hello\""} {
		if !strings.Contains(request, want) {
			t.Fatalf("expected request to contain %s: %s", want, request)
		}
	}
}

func TestCommandProviderRejectsInvalidJSONStdout(t *testing.T) {
	dir := t.TempDir()
	provider := &CommandProvider{
		name:       "bad-json",
		implements: map[string]bool{"test.bad": true},
		command:    "sh",
		args:       []string{"-c", "printf 'not json'"},
	}
	result, err := provider.Invoke(ProviderContext{Capability: "test.bad", StepDir: dir}, map[string]interface{}{})
	if err == nil {
		t.Fatal("expected invalid JSON error")
	}
	if !strings.Contains(err.Error(), "emitted invalid JSON") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := result.Artifacts["provider_stdout"]; !ok {
		t.Fatalf("expected provider stdout diagnostic artifact, got %#v", result.Artifacts)
	}
}

func TestCommandProviderReportsMissingCommand(t *testing.T) {
	provider := &CommandProvider{name: "missing", implements: map[string]bool{"test.missing": true}, command: filepath.Join(t.TempDir(), "does-not-exist")}
	_, err := provider.Invoke(ProviderContext{Capability: "test.missing"}, map[string]interface{}{})
	if err == nil {
		t.Fatal("expected missing command error")
	}
	if !strings.Contains(err.Error(), "failed before emitting JSON") || !strings.Contains(err.Error(), "test.missing") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCommandProviderTimeoutFromProviderConfig(t *testing.T) {
	provider := &CommandProvider{name: "slow", implements: map[string]bool{"test.slow": true}, command: "sh", args: []string{"-c", "sleep 1"}}
	result, err := provider.Invoke(ProviderContext{Capability: "test.slow", ProviderConfig: map[string]interface{}{"timeout_seconds": 0.01}}, map[string]interface{}{})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Outputs["exit_code"] != 124 {
		t.Fatalf("expected timeout exit code 124, got %#v", result.Outputs)
	}
}

func TestCommandProviderTimeoutFromProviderArtifact(t *testing.T) {
	provider := &CommandProvider{name: "slow", implements: map[string]bool{"test.slow": true}, command: "sh", args: []string{"-c", "sleep 1"}, timeout: 10 * time.Millisecond}
	_, err := provider.Invoke(ProviderContext{Capability: "test.slow"}, map[string]interface{}{})
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout error, got %v", err)
	}
}

func TestNewCommandProviderFromFile(t *testing.T) {
	path, err := FindRepoFile("examples/command-provider-echo/providers/echo.provider.orc.json")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := NewCommandProviderFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != "example-echo" {
		t.Fatalf("unexpected provider name %s", provider.Name())
	}
	if !provider.Supports("example.echo") {
		t.Fatal("expected provider to support example.echo")
	}
}
