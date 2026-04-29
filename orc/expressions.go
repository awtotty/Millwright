package orc

import (
	"fmt"
	"regexp"
	"strings"
)

var interpolationPattern = regexp.MustCompile(`\$\{([^}]+)\}`)
var fullInterpolationPattern = regexp.MustCompile(`^\$\{([^}]+)\}$`)

func InterpolateValue(value interface{}, context map[string]interface{}) (interface{}, error) {
	switch v := value.(type) {
	case string:
		if match := fullInterpolationPattern.FindStringSubmatch(v); match != nil {
			expr := strings.TrimSpace(match[1])
			if IsOrcExpression(expr, context) {
				return ResolveExpression(expr, context)
			}
		}
		return InterpolateString(v, context)
	case map[string]interface{}:
		out := make(map[string]interface{}, len(v))
		for key, child := range v {
			interpolated, err := InterpolateValue(child, context)
			if err != nil {
				return nil, err
			}
			out[key] = interpolated
		}
		return out, nil
	case []interface{}:
		out := make([]interface{}, len(v))
		for i, child := range v {
			interpolated, err := InterpolateValue(child, context)
			if err != nil {
				return nil, err
			}
			out[i] = interpolated
		}
		return out, nil
	default:
		return value, nil
	}
}

func InterpolateString(value string, context map[string]interface{}) (string, error) {
	var firstErr error
	result := interpolationPattern.ReplaceAllStringFunc(value, func(match string) string {
		if firstErr != nil {
			return match
		}
		expr := strings.TrimSpace(match[2 : len(match)-1])
		if !IsOrcExpression(expr, context) {
			return match
		}
		resolved, err := ResolveExpression(expr, context)
		if err != nil {
			firstErr = err
			return match
		}
		return fmt.Sprint(resolved)
	})
	if firstErr != nil {
		return "", firstErr
	}
	return result, nil
}

func IsOrcExpression(expr string, context map[string]interface{}) bool {
	root := expr
	if idx := strings.Index(root, "."); idx >= 0 {
		root = root[:idx]
	}
	root = strings.TrimSpace(root)
	_, ok := context[root]
	return ok
}

func ResolveExpression(expr string, context map[string]interface{}) (interface{}, error) {
	if expr == "" {
		return nil, fmt.Errorf("empty expression")
	}
	parts := strings.Split(expr, ".")
	var current interface{} = context
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("invalid expression %q", expr)
		}
		switch value := current.(type) {
		case map[string]interface{}:
			next, ok := value[part]
			if !ok {
				return nil, fmt.Errorf("EXPRESSION_VALUE_NOT_FOUND: %s", expr)
			}
			current = next
		case []interface{}:
			index, ok := parseExpressionIndex(part)
			if !ok || index < 0 || index >= len(value) {
				return nil, fmt.Errorf("EXPRESSION_VALUE_NOT_FOUND: %s", expr)
			}
			current = value[index]
		default:
			return nil, fmt.Errorf("EXPRESSION_VALUE_NOT_FOUND: %s", expr)
		}
	}
	return current, nil
}

func parseExpressionIndex(part string) (int, bool) {
	if part == "" {
		return 0, false
	}
	index := 0
	for _, r := range part {
		if r < '0' || r > '9' {
			return 0, false
		}
		index = index*10 + int(r-'0')
	}
	return index, true
}

func expressionContext(run map[string]interface{}) map[string]interface{} {
	spec := run["spec"].(map[string]interface{})
	invocation := spec["invocation"].(map[string]interface{})
	status := run["status"].(map[string]interface{})
	return map[string]interface{}{
		"input":     invocation["input"],
		"trigger":   invocation["trigger"],
		"steps":     stepExpressionContext(status),
		"run":       run,
		"artifacts": status["artifacts"],
	}
}

func stepExpressionContext(status map[string]interface{}) map[string]interface{} {
	steps, _ := status["steps"].(map[string]interface{})
	out := map[string]interface{}{}
	for id, raw := range steps {
		stepStatus, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		out[id] = map[string]interface{}{
			"outputs":   stepStatus["outputs"],
			"artifacts": stepStatus["artifacts"],
			"phase":     stepStatus["phase"],
		}
	}
	return out
}
