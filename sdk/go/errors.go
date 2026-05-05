package millwright

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type ValidateOptions struct {
	JSON bool
}

type ValidationResult struct {
	OK    bool      `json:"ok"`
	Kind  string    `json:"kind,omitempty"`
	Path  string    `json:"path"`
	Error *CLIError `json:"error,omitempty"`
}

type CLIError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Path       string `json:"path,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
}

func (e *CLIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Path != "" {
		return fmt.Sprintf("%s at %s: %s", e.Code, e.Path, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func NewCLIError(code, message, path, suggestion string) *CLIError {
	return &CLIError{Code: code, Message: message, Path: path, Suggestion: suggestion}
}

func emitValidationResult(result ValidationResult, options ValidateOptions) error {
	if options.JSON {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		_, _ = os.Stdout.Write(append(data, '\n'))
		if !result.OK {
			return errValidationFailed
		}
		return nil
	}

	if result.OK {
		fmt.Printf("valid %s: %s\n", result.Kind, result.Path)
		return nil
	}
	return result.Error
}

var errValidationFailed = fmt.Errorf("validation failed")

func ErrorFromValidation(err error) *CLIError {
	message := err.Error()
	path := inferValidationPath(message)
	code := inferValidationCode(message, path)
	suggestion := suggestionForValidation(code)
	return NewCLIError(code, message, path, suggestion)
}

func inferValidationPath(message string) string {
	if idx := strings.Index(message, "jsonschema: '"); idx >= 0 {
		start := idx + len("jsonschema: '")
		end := strings.Index(message[start:], "'")
		if end >= 0 {
			path := message[start : start+end]
			if strings.HasPrefix(path, "/") {
				return path
			}
		}
	}

	markers := []string{" at ", " doesn't", " missing", " invalid"}
	for _, marker := range markers {
		idx := strings.Index(message, marker)
		if idx >= 0 {
			prefix := message[:idx]
			if strings.HasPrefix(prefix, "/") {
				return prefix
			}
		}
	}
	return ""
}

func inferValidationCode(message, path string) string {
	lower := strings.ToLower(message)
	if strings.Contains(lower, "minimum") {
		if strings.Contains(path, "/retry/max_attempts") {
			return "BLUEPRINT_RETRY_MAX_ATTEMPTS_INVALID"
		}
		if strings.Contains(path, "/retry/delay_ms") {
			return "BLUEPRINT_RETRY_DELAY_MS_INVALID"
		}
		if strings.Contains(path, "/max_iterations") {
			return "BLUEPRINT_LOOP_MAX_ITERATIONS_INVALID"
		}
	}
	if strings.Contains(lower, "missing properties") || strings.Contains(lower, "missing property") {
		if strings.Contains(message, "uses") {
			return "BLUEPRINT_STEP_MISSING_USES"
		}
		if strings.Contains(message, "kind") {
			return "ARTIFACT_KIND_MISSING"
		}
		return "REQUIRED_FIELD_MISSING"
	}
	if strings.Contains(lower, "additionalproperties") || strings.Contains(lower, "additional properties") {
		if strings.Contains(message, "inputs") || strings.Contains(message, "outputs") {
			return "BLUEPRINT_PLURAL_INPUTS_OUTPUTS_NOT_ALLOWED"
		}
		return "UNKNOWN_FIELD"
	}
	if strings.Contains(lower, "const") && strings.Contains(path, "kind") {
		return "ARTIFACT_KIND_INVALID"
	}
	return "VALIDATION_FAILED"
}

func suggestionForValidation(code string) string {
	switch code {
	case "BLUEPRINT_STEP_MISSING_USES":
		return "Add a capability name to the step, such as 'shell.exec' or 'agent.code'."
	case "ARTIFACT_KIND_MISSING":
		return "Add a top-level kind such as Blueprint, Factory, or Run."
	case "ARTIFACT_KIND_INVALID":
		return "Use one of the supported kinds: Blueprint, Factory, or Run."
	case "BLUEPRINT_PLURAL_INPUTS_OUTPUTS_NOT_ALLOWED":
		return "Use singular spec.input and spec.output. Step-level outputs may still use the plural field name outputs."
	case "BLUEPRINT_RETRY_MAX_ATTEMPTS_INVALID":
		return "Set step.retry.max_attempts to an integer >= 1."
	case "BLUEPRINT_RETRY_DELAY_MS_INVALID":
		return "Set step.retry.delay_ms to an integer >= 0."
	case "BLUEPRINT_LOOP_MAX_ITERATIONS_INVALID":
		return "Set step.max_iterations to an integer >= 1 when using while loops."
	case "UNKNOWN_FIELD":
		return "Remove the unknown field or check the schema with `mw schema <kind>`."
	case "REQUIRED_FIELD_MISSING":
		return "Add the required field shown in the validation message."
	default:
		return "Run `mw schema <kind>` to inspect the expected schema."
	}
}
