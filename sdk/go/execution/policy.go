package execution

import "strings"

type RunPolicy struct {
	ReadOnly          bool
	WriteCapabilities map[string]bool
	ReadCapabilities  map[string]bool
}

func extractRunPolicy(factory map[string]interface{}) RunPolicy {
	policy := RunPolicy{WriteCapabilities: map[string]bool{}, ReadCapabilities: map[string]bool{}}
	if factory == nil {
		return policy
	}
	spec, _ := factory["spec"].(map[string]interface{})
	raw, _ := spec["policy"].(map[string]interface{})
	if raw == nil {
		return policy
	}
	if v, ok := raw["read_only"].(bool); ok {
		policy.ReadOnly = v
	}
	for _, name := range stringList(raw["write_capabilities"]) {
		policy.WriteCapabilities[name] = true
	}
	for _, name := range stringList(raw["read_capabilities"]) {
		policy.ReadCapabilities[name] = true
	}
	return policy
}

func capabilityIsWrite(capability string, policy RunPolicy) bool {
	if policy.ReadCapabilities[capability] {
		return false
	}
	if policy.WriteCapabilities[capability] {
		return true
	}
	lower := strings.ToLower(capability)
	verbs := []string{"create", "update", "delete", "open", "post", "merge", "push", "apply", "commit"}
	for _, verb := range verbs {
		if strings.Contains(lower, "."+verb) || strings.HasSuffix(lower, "."+verb) || strings.Contains(lower, "_"+verb) || strings.Contains(lower, "-"+verb) {
			return true
		}
	}
	return false
}

func stringList(v interface{}) []string {
	arr, _ := v.([]interface{})
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}
