package millwright

import (
	"fmt"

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
		"https://millwright.run/schemas/v0.1/shared.schema.json":    "shared.schema.json",
		"https://millwright.run/schemas/v0.1/blueprint.schema.json": "blueprint.schema.json",
		"https://millwright.run/schemas/v0.1/factory.schema.json":   "factory.schema.json",
		"https://millwright.run/schemas/v0.1/provider.schema.json":  "provider.schema.json",
		"https://millwright.run/schemas/v0.1/run.schema.json":       "run.schema.json",
	}
	for id, name := range resources {
		f, err := openSchema(name)
		if err != nil {
			return err
		}
		if err := compiler.AddResource(id, f); err != nil {
			f.Close()
			return fmt.Errorf("add schema resource %s: %w", id, err)
		}
		f.Close()
	}
	return nil
}

func schemaURLForKind(kind string) (string, error) {
	switch kind {
	case "Blueprint":
		return "https://millwright.run/schemas/v0.1/blueprint.schema.json", nil
	case "Factory":
		return "https://millwright.run/schemas/v0.1/factory.schema.json", nil
	case "Provider":
		return "https://millwright.run/schemas/v0.1/provider.schema.json", nil
	case "Run":
		return "https://millwright.run/schemas/v0.1/run.schema.json", nil
	default:
		return "", fmt.Errorf("unknown schema kind %q", kind)
	}
}
