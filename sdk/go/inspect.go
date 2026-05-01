package millwright

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type InspectOptions struct {
	JSON bool
}

type InspectResult struct {
	Kind         string            `json:"kind"`
	Name         string            `json:"name"`
	Version      string            `json:"version,omitempty"`
	Description  string            `json:"description,omitempty"`
	Blueprint    map[string]string `json:"blueprint,omitempty"`
	InputEmpty   bool              `json:"input_empty"`
	OutputEmpty  bool              `json:"output_empty"`
	Capabilities []string          `json:"capabilities,omitempty"`
	Steps        []InspectStep     `json:"steps,omitempty"`
	Providers    map[string]string `json:"providers,omitempty"`
	Triggers     []string          `json:"triggers,omitempty"`
}

type InspectStep struct {
	ID    string   `json:"id"`
	Name  string   `json:"name,omitempty"`
	Uses  string   `json:"uses"`
	Needs []string `json:"needs,omitempty"`
}

func InspectCommand(path string, options InspectOptions) error {
	artifact, err := LoadArtifact(path)
	if err != nil {
		return err
	}
	artifact = NormalizeArtifact(artifact)
	if err := ValidateArtifact(artifact); err != nil {
		return err
	}
	result, err := InspectArtifact(artifact)
	if err != nil {
		return err
	}
	if options.JSON {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		_, _ = os.Stdout.Write(append(data, '\n'))
		return nil
	}
	printInspectResult(result)
	return nil
}

func InspectArtifact(artifact map[string]interface{}) (InspectResult, error) {
	kind, err := Kind(artifact)
	if err != nil {
		return InspectResult{}, err
	}
	result := InspectResult{
		Kind:        kind,
		Name:        MetadataString(artifact, "name", ""),
		Version:     MetadataString(artifact, "version", ""),
		Description: MetadataString(artifact, "description", ""),
	}
	switch kind {
	case "Blueprint":
		inspectBlueprint(artifact, &result)
	case "Factory":
		inspectFactory(artifact, &result)
	case "Run":
		// Keep run inspection minimal for now.
	default:
		return InspectResult{}, fmt.Errorf("unsupported inspect kind %s", kind)
	}
	return result, nil
}

func inspectBlueprint(artifact map[string]interface{}, result *InspectResult) {
	spec, _ := artifact["spec"].(map[string]interface{})
	result.InputEmpty = isEmptySchemaContract(spec["input"])
	result.OutputEmpty = isEmptySchemaContract(spec["output"])

	capabilities := map[string]bool{}
	if requires, ok := spec["requires"].(map[string]interface{}); ok {
		if caps, ok := requires["capabilities"].([]interface{}); ok {
			for _, raw := range caps {
				if capName, ok := raw.(string); ok {
					capabilities[capName] = true
				}
			}
		}
	}
	if workflow, ok := spec["workflow"].([]interface{}); ok {
		for _, raw := range workflow {
			step, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			uses := StepString(step, "uses")
			if uses != "" {
				capabilities[uses] = true
			}
			result.Steps = append(result.Steps, InspectStep{ID: StepString(step, "id"), Name: StepString(step, "name"), Uses: uses, Needs: inspectNeeds(step)})
		}
	}
	for capability := range capabilities {
		result.Capabilities = append(result.Capabilities, capability)
	}
	sort.Strings(result.Capabilities)
}

func inspectFactory(artifact map[string]interface{}, result *InspectResult) {
	spec, _ := artifact["spec"].(map[string]interface{})
	if blueprint, ok := spec["blueprint"].(map[string]interface{}); ok {
		result.Blueprint = map[string]string{}
		for _, key := range []string{"ref", "package", "version"} {
			if value, ok := blueprint[key].(string); ok && value != "" {
				result.Blueprint[key] = value
			}
		}
	}
	result.Providers = ProviderBindingNames(artifact)
	if triggers, ok := spec["triggers"].([]interface{}); ok {
		for _, raw := range triggers {
			trigger, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if typ, ok := trigger["type"].(string); ok {
				result.Triggers = append(result.Triggers, typ)
			}
		}
	}
	sort.Strings(result.Triggers)
}

func inspectNeeds(step map[string]interface{}) []string {
	rawNeeds, ok := step["needs"].([]interface{})
	if !ok {
		return nil
	}
	needs := []string{}
	for _, raw := range rawNeeds {
		if need, ok := raw.(string); ok {
			needs = append(needs, need)
		}
	}
	return needs
}

func isEmptySchemaContract(value interface{}) bool {
	contract, ok := value.(map[string]interface{})
	if !ok {
		return true
	}
	schema, ok := contract["schema"].(map[string]interface{})
	if !ok {
		return true
	}
	properties, _ := schema["properties"].(map[string]interface{})
	additional, _ := schema["additionalProperties"].(bool)
	return schema["type"] == "object" && len(properties) == 0 && !additional
}

func printInspectResult(result InspectResult) {
	fmt.Printf("Kind: %s\n", result.Kind)
	fmt.Printf("Name: %s\n", result.Name)
	if result.Version != "" {
		fmt.Printf("Version: %s\n", result.Version)
	}
	if result.Description != "" {
		fmt.Printf("Description: %s\n", result.Description)
	}
	if len(result.Blueprint) > 0 {
		fmt.Println("\nBlueprint:")
		for _, key := range []string{"ref", "package", "version"} {
			if value := result.Blueprint[key]; value != "" {
				fmt.Printf("  %s: %s\n", key, value)
			}
		}
	}
	if result.Kind == "Blueprint" {
		fmt.Printf("\nInput empty: %t\n", result.InputEmpty)
		fmt.Printf("Output empty: %t\n", result.OutputEmpty)
	}
	if len(result.Capabilities) > 0 {
		fmt.Println("\nCapabilities:")
		for _, capability := range result.Capabilities {
			fmt.Printf("  - %s\n", capability)
		}
	}
	if len(result.Steps) > 0 {
		fmt.Println("\nWorkflow:")
		for i, step := range result.Steps {
			fmt.Printf("  %d. %s -> %s\n", i+1, step.ID, step.Uses)
		}
	}
	if len(result.Providers) > 0 {
		fmt.Println("\nProviders:")
		caps := make([]string, 0, len(result.Providers))
		for capability := range result.Providers {
			caps = append(caps, capability)
		}
		sort.Strings(caps)
		for _, capability := range caps {
			fmt.Printf("  %s -> %s\n", capability, result.Providers[capability])
		}
	}
	if len(result.Triggers) > 0 {
		fmt.Println("\nTriggers:")
		for _, trigger := range result.Triggers {
			fmt.Printf("  - %s\n", trigger)
		}
	}
}
