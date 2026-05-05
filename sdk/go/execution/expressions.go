package execution

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var interpolationPattern = regexp.MustCompile(`\$\{([^}]+)\}`)
var fullInterpolationPattern = regexp.MustCompile(`^\$\{([^}]+)\}$`)
var predicatePattern = regexp.MustCompile(`^(.+?)\s*(==|!=|>=|<=|>|<)\s*(.+)$`)

func InterpolateValue(value interface{}, context map[string]interface{}) (interface{}, error) {
	switch v := value.(type) {
	case string:
		if match := fullInterpolationPattern.FindStringSubmatch(v); match != nil {
			expr := strings.TrimSpace(match[1])
			if IsMillwrightExpression(expr, context) {
				return EvaluateExpression(expr, context)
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
		if !IsMillwrightExpression(expr, context) {
			return match
		}
		resolved, err := EvaluateExpression(expr, context)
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

func IsMillwrightExpression(expr string, context map[string]interface{}) bool {
	root := expr
	if idx := strings.Index(root, "??"); idx >= 0 {
		root = strings.TrimSpace(root[:idx])
	}
	if idx := strings.Index(root, "."); idx >= 0 {
		root = root[:idx]
	}
	root = strings.TrimSpace(root)
	_, ok := context[root]
	return ok
}

func EvaluateExpression(expr string, context map[string]interface{}) (interface{}, error) {
	parts := strings.SplitN(expr, "??", 2)
	value, err := ResolveExpression(strings.TrimSpace(parts[0]), context)
	if len(parts) == 1 {
		return value, err
	}
	if err == nil && value != nil {
		return value, nil
	}
	return resolveExpressionFallback(strings.TrimSpace(parts[1]), context)
}

func resolveExpressionFallback(value string, context map[string]interface{}) (interface{}, error) {
	if IsMillwrightExpression(value, context) {
		return EvaluateExpression(value, context)
	}
	if value == "null" {
		return nil, nil
	}
	if value == "true" {
		return true, nil
	}
	if value == "false" {
		return false, nil
	}
	if (strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) || (strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) {
		return value[1 : len(value)-1], nil
	}
	if number, err := strconv.ParseFloat(value, 64); err == nil {
		return number, nil
	}
	return nil, fmt.Errorf("unsupported fallback expression %q", value)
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

func EvaluatePredicate(value string, context map[string]interface{}) (bool, error) {
	match := fullInterpolationPattern.FindStringSubmatch(strings.TrimSpace(value))
	if match == nil {
		return false, fmt.Errorf("predicate must be a full expression like ${...}")
	}
	return evaluatePredicateExpr(strings.TrimSpace(match[1]), context)
}

func evaluatePredicateExpr(expr string, context map[string]interface{}) (bool, error) {
	if parts := strings.Split(expr, "||"); len(parts) > 1 {
		for _, part := range parts {
			value, err := evaluatePredicateExpr(strings.TrimSpace(part), context)
			if err != nil {
				return false, err
			}
			if value {
				return true, nil
			}
		}
		return false, nil
	}
	if parts := strings.Split(expr, "&&"); len(parts) > 1 {
		for _, part := range parts {
			value, err := evaluatePredicateExpr(strings.TrimSpace(part), context)
			if err != nil {
				return false, err
			}
			if !value {
				return false, nil
			}
		}
		return true, nil
	}
	if expr == "true" {
		return true, nil
	}
	if expr == "false" {
		return false, nil
	}
	parts := predicatePattern.FindStringSubmatch(expr)
	if parts == nil {
		if IsMillwrightExpression(expr, context) {
			resolved, err := EvaluateExpression(expr, context)
			if err != nil {
				return false, err
			}
			truth, ok := boolValue(resolved)
			if !ok {
				return false, fmt.Errorf("predicate expression %q did not resolve to a boolean", expr)
			}
			return truth, nil
		}
		return false, fmt.Errorf("unsupported predicate expression %q", expr)
	}
	left, err := resolvePredicateOperand(strings.TrimSpace(parts[1]), context)
	if err != nil {
		return false, err
	}
	right, err := resolvePredicateOperand(strings.TrimSpace(parts[3]), context)
	if err != nil {
		return false, err
	}
	return comparePredicateOperands(left, parts[2], right)
}

func resolvePredicateOperand(value string, context map[string]interface{}) (interface{}, error) {
	if IsMillwrightExpression(value, context) {
		return EvaluateExpression(value, context)
	}
	if (strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) || (strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) {
		return value[1 : len(value)-1], nil
	}
	if value == "true" {
		return true, nil
	}
	if value == "false" {
		return false, nil
	}
	if number, err := strconv.ParseFloat(value, 64); err == nil {
		return number, nil
	}
	return nil, fmt.Errorf("unsupported predicate operand %q", value)
}

func comparePredicateOperands(left interface{}, op string, right interface{}) (bool, error) {
	if leftNumber, ok := numberValue(left); ok {
		rightNumber, ok := numberValue(right)
		if !ok {
			return false, fmt.Errorf("cannot compare number with %T", right)
		}
		switch op {
		case "==":
			return leftNumber == rightNumber, nil
		case "!=":
			return leftNumber != rightNumber, nil
		case ">":
			return leftNumber > rightNumber, nil
		case ">=":
			return leftNumber >= rightNumber, nil
		case "<":
			return leftNumber < rightNumber, nil
		case "<=":
			return leftNumber <= rightNumber, nil
		}
	}
	if leftBool, ok := boolValue(left); ok {
		rightBool, ok := boolValue(right)
		if !ok {
			return false, fmt.Errorf("cannot compare bool with %T", right)
		}
		switch op {
		case "==":
			return leftBool == rightBool, nil
		case "!=":
			return leftBool != rightBool, nil
		default:
			return false, fmt.Errorf("operator %s is not supported for bool", op)
		}
	}
	leftString := fmt.Sprint(left)
	rightString := fmt.Sprint(right)
	switch op {
	case "==":
		return leftString == rightString, nil
	case "!=":
		return leftString != rightString, nil
	default:
		return false, fmt.Errorf("operator %s is not supported for strings", op)
	}
}

func numberValue(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}

func boolValue(value interface{}) (bool, bool) {
	v, ok := value.(bool)
	return v, ok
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
	return expressionContextWithVars(run, nil)
}

func expressionContextWithVars(run map[string]interface{}, vars map[string]interface{}) map[string]interface{} {
	return expressionContextWithVarsAndExtra(run, vars, nil)
}

func expressionContextWithVarsAndExtra(run map[string]interface{}, vars map[string]interface{}, extra map[string]interface{}) map[string]interface{} {
	spec := run["spec"].(map[string]interface{})
	invocation := spec["invocation"].(map[string]interface{})
	status := run["status"].(map[string]interface{})
	ctx := map[string]interface{}{
		"input":     invocation["input"],
		"trigger":   invocation["trigger"],
		"steps":     stepExpressionContext(status),
		"run":       run,
		"artifacts": status["artifacts"],
		"vars":      vars,
	}
	for k, v := range extra {
		ctx[k] = v
	}
	return ctx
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
