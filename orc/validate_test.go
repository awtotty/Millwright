package orc

import (
	"errors"
	"testing"
)

func TestValidateExamples(t *testing.T) {
	examples := []string{
		"examples/hello-shell/hello-shell.orc.json",
		"examples/hello-shell/hello-shell.factory.orc.json",
		"examples/hello-input/hello-input.orc.json",
		"examples/hello-output/hello-output.orc.json",
		"examples/conditionals/conditionals.orc.json",
		"examples/shell-output-file/shell-output-file.orc.json",
		"examples/command-provider-echo/providers/echo.provider.orc.json",
		"examples/github-pr-latest-gh-cli/providers/gh-cli.provider.orc.json",
		"examples/pr-review-latest-gh-cli/providers/claude-cli.provider.orc.json",
		"examples/command-provider-echo/echo.orc.json",
		"examples/command-provider-echo/echo.factory.orc.json",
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
		"orc":  "0.1",
		"kind": "Blueprint",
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
	err := ValidateCommandWithOptions("does-not-exist.orc.json", ValidateOptions{JSON: true})
	if !errors.Is(err, errValidationFailed) {
		t.Fatalf("expected errValidationFailed, got %v", err)
	}
}

func TestValidateRejectsStepWithoutUses(t *testing.T) {
	artifact := map[string]interface{}{
		"orc":  "0.1",
		"kind": "Blueprint",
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
