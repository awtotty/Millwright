package execution

import (
	"os"
	"path/filepath"
	"testing"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type testProvider struct{}

func (testProvider) Name() string { return "test-provider" }

func (testProvider) Supports(capability string) bool { return capability == "test.echo" }

func (testProvider) Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error) {
	return ProviderResult{
		Outputs: map[string]interface{}{
			"message": input["message"],
			"config":  ctx.ProviderConfig,
		},
		Logs: "test provider invoked",
	}, nil
}

func TestLocalRunnerRunFileUsesDefaultProviders(t *testing.T) {
	blueprintPath, err := millwright.FindRepoFile("examples/hello-shell/blueprint.mw.json")
	if err != nil {
		t.Fatal(err)
	}

	runner := NewLocalRunner()
	result, err := runner.RunFile(blueprintPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}

	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	if got := status["phase"]; got != "succeeded" {
		t.Fatalf("expected succeeded phase, got %#v", got)
	}
}

func TestLocalRunnerRunFileLoadsFactoryLocalProviders(t *testing.T) {
	dir := t.TempDir()
	providersDir := filepath.Join(dir, "providers")
	if err := os.MkdirAll(providersDir, 0755); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(providersDir, "echo-provider.sh")
	if err := os.WriteFile(scriptPath, []byte("#!/usr/bin/env sh\ncat >/dev/null\nprintf '%s\\n' '{\"outputs\":{\"message\":\"factory local\"},\"artifacts\":{},\"logs\":\"ok\"}'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	providerPath := filepath.Join(providersDir, "echo.provider.mw.json")
	if err := writeJSONFile(providerPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Provider",
		"metadata":   map[string]interface{}{"name": "factory-local-echo"},
		"spec": map[string]interface{}{
			"implements": []interface{}{"test.echo"},
			"command":    map[string]interface{}{"command": "./echo-provider.sh"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "factory-local-provider"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{map[string]interface{}{"id": "echo", "uses": "test.echo", "with": map[string]interface{}{}}},
			"output": map[string]interface{}{
				"schema": map[string]interface{}{"type": "object", "properties": map[string]interface{}{"message": map[string]interface{}{"type": "string"}}, "required": []interface{}{"message"}, "additionalProperties": false},
				"values": map[string]interface{}{"message": "${steps.echo.outputs.message}"},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Factory",
		"metadata":   map[string]interface{}{"name": "factory-local-provider"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "local"},
			"providers": map[string]interface{}{"test.echo": map[string]interface{}{"provider": "factory-local-echo"}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	runner := NewLocalRunner()
	result, err := runner.RunFile(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}

	run := loadTestArtifact(t, result.RunPath)
	output := run["status"].(map[string]interface{})["output"].(map[string]interface{})
	if got := output["message"]; got != "factory local" {
		t.Fatalf("expected factory-local provider output, got %#v", output)
	}
}

func TestLocalRunnerFactoryBindingUsesRegisteredProvider(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.mw.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "custom-provider-factory"},
		"spec": map[string]interface{}{
			"requires": map[string]interface{}{"capabilities": []interface{}{"test.echo"}},
			"workflow": []interface{}{
				map[string]interface{}{"id": "echo", "uses": "test.echo", "with": map[string]interface{}{"message": "factory-bound"}},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.mw.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Factory",
		"metadata":   map[string]interface{}{"name": "custom-provider-factory"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "local"},
			"providers": map[string]interface{}{
				"test.echo": map[string]interface{}{
					"provider": "test-provider",
					"config": map[string]interface{}{
						"prefix": "configured",
					},
				},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}

	runner := NewLocalRunner()
	runner.RegisterProvider(testProvider{})
	result, err := runner.RunFile(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".mw", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}

	run := loadTestArtifact(t, result.RunPath)
	steps := run["status"].(map[string]interface{})["steps"].(map[string]interface{})
	step := steps["echo"].(map[string]interface{})
	if got := step["provider"]; got != "test-provider" {
		t.Fatalf("expected factory-bound provider, got %#v", got)
	}
	outputs := step["outputs"].(map[string]interface{})
	config := outputs["config"].(map[string]interface{})
	if got := config["prefix"]; got != "configured" {
		t.Fatalf("expected provider config in context, got %#v", config)
	}
}
