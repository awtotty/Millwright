package millwright

import "testing"

func TestInferValidationCodeRetryFields(t *testing.T) {
	errRetry := "validation failed: jsonschema: '/spec/workflow/0/retry/max_attempts' does not validate with x/minimum: must be >= 1 but found 0"
	codeRetry := inferValidationCode(errRetry, inferValidationPath(errRetry))
	if codeRetry != "BLUEPRINT_RETRY_MAX_ATTEMPTS_INVALID" {
		t.Fatalf("unexpected code for retry max_attempts: %s", codeRetry)
	}

	errDelay := "validation failed: jsonschema: '/spec/workflow/0/retry/delay_ms' does not validate with x/minimum: must be >= 0 but found -1"
	codeDelay := inferValidationCode(errDelay, inferValidationPath(errDelay))
	if codeDelay != "BLUEPRINT_RETRY_DELAY_MS_INVALID" {
		t.Fatalf("unexpected code for retry delay_ms: %s", codeDelay)
	}
}
