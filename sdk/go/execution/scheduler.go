package execution

import (
	"fmt"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type ScheduledStep struct {
	Step  map[string]interface{}
	Needs []string
	Index int
}

func ScheduleWorkflow(workflow []interface{}) ([]ScheduledStep, error) {
	steps := make([]ScheduledStep, 0, len(workflow))
	seen := map[string]bool{}
	stepByID := map[string]ScheduledStep{}

	for i, raw := range workflow {
		step, ok := raw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("workflow step at index %d must be an object", i)
		}
		id := millwright.StepString(step, "id")
		if id == "" {
			return nil, fmt.Errorf("workflow step at index %d is missing id", i)
		}
		if seen[id] {
			return nil, fmt.Errorf("duplicate step id %q", id)
		}
		seen[id] = true
		needs, err := stepNeeds(step, i, workflow)
		if err != nil {
			return nil, err
		}
		scheduled := ScheduledStep{Step: step, Needs: needs, Index: i}
		steps = append(steps, scheduled)
		stepByID[id] = scheduled
	}

	for _, step := range steps {
		for _, need := range step.Needs {
			if !seen[need] {
				return nil, fmt.Errorf("step %q needs unknown step %q", millwright.StepString(step.Step, "id"), need)
			}
		}
	}

	ordered, err := topologicalOrder(steps, stepByID)
	if err != nil {
		return nil, err
	}
	return ordered, nil
}

func stepNeeds(step map[string]interface{}, index int, workflow []interface{}) ([]string, error) {
	if rawNeeds, ok := step["needs"]; ok {
		list, ok := rawNeeds.([]interface{})
		if !ok {
			return nil, fmt.Errorf("step %q needs must be an array", millwright.StepString(step, "id"))
		}
		needs := make([]string, 0, len(list))
		for _, raw := range list {
			need, ok := raw.(string)
			if !ok || need == "" {
				return nil, fmt.Errorf("step %q needs entries must be non-empty strings", millwright.StepString(step, "id"))
			}
			needs = append(needs, need)
		}
		return needs, nil
	}
	if index == 0 {
		return []string{}, nil
	}
	previous, _ := workflow[index-1].(map[string]interface{})
	return []string{millwright.StepString(previous, "id")}, nil
}

func topologicalOrder(steps []ScheduledStep, stepByID map[string]ScheduledStep) ([]ScheduledStep, error) {
	state := map[string]int{}
	ordered := []ScheduledStep{}

	var visit func(ScheduledStep) error
	visit = func(step ScheduledStep) error {
		id := millwright.StepString(step.Step, "id")
		switch state[id] {
		case 1:
			return fmt.Errorf("workflow dependency cycle detected at step %q", id)
		case 2:
			return nil
		}
		state[id] = 1
		for _, need := range step.Needs {
			dependency := stepByID[need]
			if err := visit(dependency); err != nil {
				return err
			}
		}
		state[id] = 2
		ordered = append(ordered, step)
		return nil
	}

	for _, step := range steps {
		if err := visit(step); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}
