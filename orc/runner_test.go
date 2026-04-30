package orc

import (
	"path/filepath"
	"testing"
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
	blueprintPath, err := FindRepoFile("examples/hello-shell.orc.json")
	if err != nil {
		t.Fatal(err)
	}

	runner := NewLocalRunner()
	result, err := runner.RunFile(blueprintPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".orc", "runs"), Now: fixedRunTime()})
	if err != nil {
		t.Fatal(err)
	}

	run := loadTestArtifact(t, result.RunPath)
	status := run["status"].(map[string]interface{})
	if got := status["phase"]; got != "succeeded" {
		t.Fatalf("expected succeeded phase, got %#v", got)
	}
}

func TestLocalRunnerFactoryBindingUsesRegisteredProvider(t *testing.T) {
	dir := t.TempDir()
	blueprintPath := filepath.Join(dir, "blueprint.orc.json")
	if err := writeJSONFile(blueprintPath, map[string]interface{}{
		"orc":      "0.1",
		"kind":     "Blueprint",
		"metadata": map[string]interface{}{"name": "custom-provider-factory"},
		"spec": map[string]interface{}{
			"requires": map[string]interface{}{"capabilities": []interface{}{"test.echo"}},
			"workflow": []interface{}{
				map[string]interface{}{"id": "echo", "uses": "test.echo", "with": map[string]interface{}{"message": "factory-bound"}},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	factoryPath := filepath.Join(dir, "factory.orc.json")
	if err := writeJSONFile(factoryPath, map[string]interface{}{
		"orc":      "0.1",
		"kind":     "Factory",
		"metadata": map[string]interface{}{"name": "custom-provider-factory"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.orc.json"},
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
	result, err := runner.RunFile(factoryPath, RunOptions{RunsRoot: filepath.Join(t.TempDir(), ".orc", "runs"), Now: fixedRunTime()})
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
