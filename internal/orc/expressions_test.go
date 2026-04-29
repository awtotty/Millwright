package orc

import "testing"

func TestInterpolateString(t *testing.T) {
	context := map[string]interface{}{
		"input": map[string]interface{}{
			"name": "orc",
		},
	}
	got, err := InterpolateString("hello ${input.name}", context)
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello orc" {
		t.Fatalf("expected hello orc, got %q", got)
	}
}

func TestInterpolateStringMissingValue(t *testing.T) {
	_, err := InterpolateString("hello ${input.missing}", map[string]interface{}{"input": map[string]interface{}{}})
	if err == nil {
		t.Fatal("expected missing expression value to fail")
	}
}
