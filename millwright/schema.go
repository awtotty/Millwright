package millwright

import (
	"fmt"
)

func SchemaCommand(kind string) error {
	name, err := schemaFileForKind(kind)
	if err != nil {
		return err
	}
	data, err := schemaFS.ReadFile("schemas/" + name)
	if err != nil {
		return err
	}
	fmt.Print(string(data))
	return nil
}

func schemaFileForKind(kind string) (string, error) {
	switch kind {
	case "Blueprint":
		return "blueprint.schema.json", nil
	case "Factory":
		return "factory.schema.json", nil
	case "Provider":
		return "provider.schema.json", nil
	case "Run":
		return "run.schema.json", nil
	case "shared", "Shared":
		return "shared.schema.json", nil
	default:
		return "", fmt.Errorf("unknown schema kind %q; use Blueprint, Factory, Provider, Run, or shared", kind)
	}
}
