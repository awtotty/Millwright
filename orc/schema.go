package orc

import (
	"fmt"
	"os"
	"path/filepath"
)

func SchemaPathForKind(kind string) (string, error) {
	switch kind {
	case "Blueprint":
		return "schemas/blueprint.schema.json", nil
	case "Factory":
		return "schemas/factory.schema.json", nil
	case "Provider":
		return "schemas/provider.schema.json", nil
	case "Run":
		return "schemas/run.schema.json", nil
	case "shared", "Shared":
		return "schemas/shared.schema.json", nil
	default:
		return "", fmt.Errorf("unknown schema kind %q", kind)
	}
}

func SchemaCommand(kind string) error {
	path, err := SchemaPathForKind(kind)
	if err != nil {
		return err
	}
	path, err = FindRepoFile(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Print(string(data))
	return nil
}

func FindRepoFile(rel string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(wd, rel)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			break
		}
		wd = parent
	}
	return "", fmt.Errorf("could not find %s from current directory", rel)
}
