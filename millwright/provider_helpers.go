package millwright

import (
	"os/exec"
	"time"
)

func commandExitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return 1
}

func durationInput(input map[string]interface{}, key string) time.Duration {
	if input == nil {
		return 0
	}
	value, ok := input[key]
	if !ok {
		return 0
	}
	switch v := value.(type) {
	case int:
		if v > 0 {
			return time.Duration(v) * time.Second
		}
	case int64:
		if v > 0 {
			return time.Duration(v) * time.Second
		}
	case float64:
		if v > 0 {
			return time.Duration(v * float64(time.Second))
		}
	}
	return 0
}

func stringInput(input map[string]interface{}, key string) (string, bool) {
	if input == nil {
		return "", false
	}
	value, ok := input[key].(string)
	return value, ok
}

func stringSliceInput(input map[string]interface{}, key string) []string {
	raw, ok := input[key].([]interface{})
	if !ok {
		return nil
	}
	values := []string{}
	for _, item := range raw {
		value, ok := item.(string)
		if ok {
			values = append(values, value)
		}
	}
	return values
}
