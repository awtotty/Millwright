package execution

import (
	"fmt"
	"strings"
)

func expandWorkflow(workflow []interface{}, context map[string]interface{}) ([]interface{}, error) {
	var out []interface{}
	for _, raw := range workflow {
		step, ok := raw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("workflow step must be an object")
		}
		if _, ok := step["for_each"]; !ok {
			out = append(out, step)
			continue
		}
		expanded, err := expandForEachStep(step, context)
		if err != nil {
			return nil, err
		}
		out = append(out, expanded...)
	}
	return out, nil
}

func expandForEachStep(step map[string]interface{}, context map[string]interface{}) ([]interface{}, error) {
	stepID, _ := step["id"].(string)
	rawExpr, _ := step["for_each"].(string)
	if strings.TrimSpace(rawExpr) == "" {
		return nil, fmt.Errorf("step %q for_each must be a non-empty expression", stepID)
	}
	items, err := resolveForEachItems(rawExpr, context)
	if err != nil {
		return nil, fmt.Errorf("step %q for_each: %w", stepID, err)
	}
	rawDo, _ := step["do"].([]interface{})
	if len(rawDo) == 0 {
		return nil, fmt.Errorf("step %q for_each must include non-empty do", stepID)
	}
	alias, _ := step["as"].(string)
	if strings.TrimSpace(alias) == "" {
		alias = "item"
	}

	needs := listStrings(step["needs"])
	result := []interface{}{}
	for i, item := range items {
		itemContext := cloneContext(context)
		itemContext[alias] = item
		itemContext["index"] = i
		var prev string
		idMap := map[string]string{}
		for j, rawChild := range rawDo {
			child, ok := rawChild.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("step %q do[%d] must be an object", stepID, j)
			}
			childID, _ := child["id"].(string)
			if strings.TrimSpace(childID) == "" {
				return nil, fmt.Errorf("step %q do[%d] missing id", stepID, j)
			}
			newStep := cloneMap(child)
			newID := fmt.Sprintf("%s_%d_%s", stepID, i, childID)
			newStep["id"] = newID
			idMap[childID] = newID
			if with, ok := newStep["with"]; ok {
				interpolated, ierr := InterpolateValue(with, itemContext)
				if ierr != nil {
					return nil, ierr
				}
				newStep["with"] = interpolated
			}
			if rawNeeds, ok := newStep["needs"]; ok {
				n := listStrings(rawNeeds)
				mapped := make([]interface{}, 0, len(n))
				for _, dep := range n {
					if m, ok := idMap[dep]; ok {
						mapped = append(mapped, m)
					} else {
						mapped = append(mapped, dep)
					}
				}
				newStep["needs"] = mapped
			} else if prev != "" {
				newStep["needs"] = []interface{}{prev}
			} else if len(needs) > 0 {
				mapped := make([]interface{}, 0, len(needs))
				for _, dep := range needs {
					mapped = append(mapped, dep)
				}
				newStep["needs"] = mapped
			}
			prev = newID
			result = append(result, newStep)
		}
	}
	return result, nil
}

func resolveForEachItems(expr string, context map[string]interface{}) ([]interface{}, error) {
	value := strings.TrimSpace(expr)
	if strings.HasPrefix(value, "${") && strings.HasSuffix(value, "}") {
		value = strings.TrimSpace(value[2 : len(value)-1])
	}
	resolved, err := EvaluateExpression(value, context)
	if err != nil {
		return nil, err
	}
	items, ok := resolved.([]interface{})
	if !ok {
		return nil, fmt.Errorf("expression must resolve to an array")
	}
	return items, nil
}

func listStrings(v interface{}) []string {
	arr, _ := v.([]interface{})
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}

func cloneContext(in map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneMap(in map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
