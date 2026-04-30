package orc

import (
	"os/exec"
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
