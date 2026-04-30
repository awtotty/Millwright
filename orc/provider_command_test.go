package orc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func TestNewCommandProviderFromFile(t *testing.T) {
	path, err := FindRepoFile("examples/providers/echo.provider.orc.json")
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
