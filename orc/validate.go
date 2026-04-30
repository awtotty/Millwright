package orc

import (
	"fmt"
	"os"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

func ValidateCommand(path string) error {
	return ValidateCommandWithOptions(path, ValidateOptions{})
}

func ValidateCommandWithOptions(path string, options ValidateOptions) error {
	artifact, err := LoadArtifact(path)
	if err != nil {
		return emitValidationResult(ValidationResult{
			OK:    false,
			Path:  path,
			Error: NewCLIError("ARTIFACT_LOAD_FAILED", err.Error(), "", "Check that the artifact path exists and contains valid JSON or YAML."),
		}, options)
	}
	artifact = NormalizeArtifact(artifact)
	kind, kindErr := Kind(artifact)
	if kindErr != nil {
		return emitValidationResult(ValidationResult{
			OK:    false,
			Path:  path,
			Error: NewCLIError("ARTIFACT_KIND_MISSING", kindErr.Error(), "/kind", "Add a top-level kind such as Blueprint, Factory, or Run."),
		}, options)
	}
	if err := ValidateArtifact(artifact); err != nil {
		return emitValidationResult(ValidationResult{
			OK:    false,
			Kind:  kind,
			Path:  path,
			Error: ErrorFromValidation(err),
		}, options)
	}
	return emitValidationResult(ValidationResult{OK: true, Kind: kind, Path: path}, options)
}

func ValidateArtifact(artifact map[string]interface{}) error {
	kind, err := Kind(artifact)
	if err != nil {
		return err
	}
	compiler := jsonschema.NewCompiler()
	compiler.ExtractAnnotations = true
	if err := addSchemaResources(compiler); err != nil {
		return err
	}
	schemaURL, err := schemaURLForKind(kind)
	if err != nil {
		return err
	}
	schema, err := compiler.Compile(schemaURL)
	if err != nil {
		return fmt.Errorf("compile schema: %w", err)
	}
	if err := schema.Validate(artifact); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	return nil
}

func addSchemaResources(compiler *jsonschema.Compiler) error {
	resources := map[string]string{
		"https://orc.dev/schemas/v0.1/shared.schema.json":    "schemas/shared.schema.json",
		"https://orc.dev/schemas/v0.1/blueprint.schema.json": "schemas/blueprint.schema.json",
		"https://orc.dev/schemas/v0.1/factory.schema.json":   "schemas/factory.schema.json",
		"https://orc.dev/schemas/v0.1/provider.schema.json":  "schemas/provider.schema.json",
		"https://orc.dev/schemas/v0.1/run.schema.json":       "schemas/run.schema.json",
	}
	for id, path := range resources {
		path, err := FindRepoFile(path)
		if err != nil {
			return err
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		if err := compiler.AddResource(id, file); err != nil {
			file.Close()
			return fmt.Errorf("add schema resource %s: %w", id, err)
		}
		file.Close()
	}
	return nil
}

func schemaURLForKind(kind string) (string, error) {
	switch kind {
	case "Blueprint":
		return "https://orc.dev/schemas/v0.1/blueprint.schema.json", nil
	case "Factory":
		return "https://orc.dev/schemas/v0.1/factory.schema.json", nil
	case "Provider":
		return "https://orc.dev/schemas/v0.1/provider.schema.json", nil
	case "Run":
		return "https://orc.dev/schemas/v0.1/run.schema.json", nil
	default:
		return "", fmt.Errorf("unknown schema kind %q", kind)
	}
}
