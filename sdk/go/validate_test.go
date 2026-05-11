package millwright

import (
	"errors"
	"testing"
)

func TestValidateExamples(t *testing.T) {
	examples := []string{
		"examples/hello-shell/blueprint.mw.json",
		"examples/hello-shell/factory.mw.json",
		"examples/hello-input/blueprint.mw.json",
		"examples/hello-output/blueprint.mw.json",
		"examples/conditionals/blueprint.mw.json",
		"examples/shell-output-file/blueprint.mw.json",
		"examples/command-provider-echo/providers/echo.provider.mw.json",
		"examples/linear-planned-to-pr/providers/linear-graphql.provider.mw.json",
		"examples/linear-planned-to-pr/providers/claude-cli.provider.mw.json",
		"examples/command-provider-echo/blueprint.mw.json",
		"examples/command-provider-echo/factory.mw.json",
	}

	for _, example := range examples {
		example := example
		t.Run(example, func(t *testing.T) {
			path, err := FindRepoFile(example)
			if err != nil {
				t.Fatal(err)
			}
			artifact, err := LoadArtifact(path)
			if err != nil {
				t.Fatal(err)
			}
			artifact = NormalizeArtifact(artifact)
			if err := ValidateArtifact(artifact); err != nil {
				t.Fatalf("expected %s to validate: %v", example, err)
			}
		})
	}
}

func TestValidateRejectsOldPluralBlueprintFields(t *testing.T) {
	artifact := map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata": map[string]interface{}{
			"name": "bad-blueprint",
		},
		"spec": map[string]interface{}{
			"inputs": map[string]interface{}{},
			"workflow": []interface{}{
				map[string]interface{}{
					"id":   "test",
					"uses": "shell.exec",
				},
			},
		},
	}

	if err := ValidateArtifact(artifact); err == nil {
		t.Fatal("expected validation to reject spec.inputs")
	}
}

func TestValidateJSONResultFailureDoesNotReturnRawCLIError(t *testing.T) {
	err := ValidateCommandWithOptions("does-not-exist.mw.json", ValidateOptions{JSON: true})
	if !errors.Is(err, errValidationFailed) {
		t.Fatalf("expected errValidationFailed, got %v", err)
	}
}

func TestValidateRejectsStepWithoutUses(t *testing.T) {
	artifact := map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata": map[string]interface{}{
			"name": "bad-blueprint",
		},
		"spec": map[string]interface{}{
			"workflow": []interface{}{
				map[string]interface{}{
					"id": "test",
				},
			},
		},
	}
	artifact = NormalizeArtifact(artifact)

	if err := ValidateArtifact(artifact); err == nil {
		t.Fatal("expected validation to reject step without uses")
	}
}
