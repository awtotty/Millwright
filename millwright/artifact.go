package millwright

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func LoadArtifact(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var value interface{}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &value); err != nil {
			return nil, fmt.Errorf("parse yaml: %w", err)
		}
		value = normalizeYAML(value)
	case ".json":
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, fmt.Errorf("parse json: %w", err)
		}
	default:
		if err := json.Unmarshal(data, &value); err != nil {
			var yamlValue interface{}
			if yerr := yaml.Unmarshal(data, &yamlValue); yerr != nil {
				return nil, fmt.Errorf("parse artifact as json (%v) or yaml (%v)", err, yerr)
			}
			value = normalizeYAML(yamlValue)
		}
	}

	obj, ok := value.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("artifact root must be an object")
	}
	return obj, nil
}

func Kind(artifact map[string]interface{}) (string, error) {
	kind, ok := artifact["kind"].(string)
	if !ok || kind == "" {
		return "", fmt.Errorf("artifact is missing string field 'kind'")
	}
	return kind, nil
}

func MarshalCanonical(value interface{}) ([]byte, error) {
	return json.MarshalIndent(value, "", "  ")
}

func normalizeYAML(v interface{}) interface{} {
	switch x := v.(type) {
	case map[string]interface{}:
		m := make(map[string]interface{}, len(x))
		for k, v := range x {
			m[k] = normalizeYAML(v)
		}
		return m
	case map[interface{}]interface{}:
		m := make(map[string]interface{}, len(x))
		for k, v := range x {
			m[fmt.Sprint(k)] = normalizeYAML(v)
		}
		return m
	case []interface{}:
		for i := range x {
			x[i] = normalizeYAML(x[i])
		}
		return x
	default:
		return v
	}
}
