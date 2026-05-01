package millwright

func NormalizeArtifact(artifact map[string]interface{}) map[string]interface{} {
	kind, _ := artifact["kind"].(string)
	if kind == "Blueprint" {
		normalizeBlueprint(artifact)
	}
	return artifact
}

func normalizeBlueprint(artifact map[string]interface{}) {
	spec, ok := artifact["spec"].(map[string]interface{})
	if !ok {
		return
	}
	if _, ok := spec["input"]; !ok {
		spec["input"] = map[string]interface{}{
			"schema": EmptyObjectSchema(),
		}
	} else if input, ok := spec["input"].(map[string]interface{}); ok {
		if _, ok := input["schema"]; !ok {
			input["schema"] = EmptyObjectSchema()
		}
	}
	if _, ok := spec["output"]; !ok {
		spec["output"] = map[string]interface{}{
			"schema": EmptyObjectSchema(),
			"values": map[string]interface{}{},
		}
	} else if output, ok := spec["output"].(map[string]interface{}); ok {
		if _, ok := output["schema"]; !ok {
			output["schema"] = EmptyObjectSchema()
		}
		if _, ok := output["values"]; !ok {
			output["values"] = map[string]interface{}{}
		}
	}
}
