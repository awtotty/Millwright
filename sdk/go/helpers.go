package millwright

// MetadataString returns artifact.metadata[key] as a string, or fallback when missing or empty.
func MetadataString(artifact map[string]interface{}, key, fallback string) string {
	metadata, _ := artifact["metadata"].(map[string]interface{})
	value, _ := metadata[key].(string)
	if value == "" {
		return fallback
	}
	return value
}

// StepString returns step[key] as a string, or "" when missing.
func StepString(step map[string]interface{}, key string) string {
	value, _ := step[key].(string)
	return value
}

// ProviderBindingNames returns capability -> provider name from a Factory artifact.
func ProviderBindingNames(factory map[string]interface{}) map[string]string {
	providers := map[string]string{}
	spec, _ := factory["spec"].(map[string]interface{})
	rawBindings, _ := spec["providers"].(map[string]interface{})
	for capability, raw := range rawBindings {
		binding, _ := raw.(map[string]interface{})
		name, _ := binding["provider"].(string)
		if name != "" {
			providers[capability] = name
		}
	}
	return providers
}

// EmptyObjectSchema returns the default JSON schema used when a blueprint omits an explicit
// input or output schema. It accepts any object.
func EmptyObjectSchema() map[string]interface{} {
	return map[string]interface{}{
		"type":                 "object",
		"properties":           map[string]interface{}{},
		"additionalProperties": true,
	}
}
