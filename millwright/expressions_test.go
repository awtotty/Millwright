package millwright

import "testing"

func TestInterpolateString(t *testing.T) {
	context := map[string]interface{}{
		"input": map[string]interface{}{
			"name": "millwright",
		},
	}
	got, err := InterpolateString("hello ${input.name}", context)
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello millwright" {
		t.Fatalf("expected hello millwright, got %q", got)
	}
}

func TestInterpolateValuePreservesFullExpressionType(t *testing.T) {
	context := map[string]interface{}{"steps": map[string]interface{}{"one": map[string]interface{}{"outputs": map[string]interface{}{"count": float64(2), "ok": true}}}}
	got, err := InterpolateValue(map[string]interface{}{"count": "${steps.one.outputs.count}", "ok": "${steps.one.outputs.ok}", "message": "count=${steps.one.outputs.count}"}, context)
	if err != nil {
		t.Fatal(err)
	}
	obj := got.(map[string]interface{})
	if obj["count"] != float64(2) {
		t.Fatalf("expected numeric count to be preserved, got %#v", obj["count"])
	}
	if obj["ok"] != true {
		t.Fatalf("expected bool ok to be preserved, got %#v", obj["ok"])
	}
	if obj["message"] != "count=2" {
		t.Fatalf("expected embedded expression to stringify, got %#v", obj["message"])
	}
}

func TestInterpolateStringLeavesShellParameterExpansion(t *testing.T) {
	got, err := InterpolateString("echo ${MW_PR_REVIEW_COMMAND:-}", map[string]interface{}{"input": map[string]interface{}{}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "echo ${MW_PR_REVIEW_COMMAND:-}" {
		t.Fatalf("expected shell parameter expansion to remain unchanged, got %q", got)
	}
}

func TestInterpolateValueFallbackExpression(t *testing.T) {
	context := map[string]interface{}{"steps": map[string]interface{}{"candidate": map[string]interface{}{"outputs": map[string]interface{}{"final_status": "review_generated"}}}}
	got, err := InterpolateValue(map[string]interface{}{
		"status": "${steps.post.outputs.status ?? steps.candidate.outputs.final_status}",
		"body":   "${steps.draft.outputs.body ?? null}",
		"posted": "${steps.post.outputs.posted ?? false}",
	}, context)
	if err != nil {
		t.Fatal(err)
	}
	obj := got.(map[string]interface{})
	if obj["status"] != "review_generated" {
		t.Fatalf("expected fallback status, got %#v", obj["status"])
	}
	if obj["body"] != nil {
		t.Fatalf("expected nil fallback body, got %#v", obj["body"])
	}
	if obj["posted"] != false {
		t.Fatalf("expected false fallback posted, got %#v", obj["posted"])
	}
}

func TestEvaluatePredicateComparisons(t *testing.T) {
	context := map[string]interface{}{
		"steps": map[string]interface{}{"reviews": map[string]interface{}{"outputs": map[string]interface{}{"count": float64(0)}}},
		"vars":  map[string]interface{}{"post_review": "true"},
	}
	for _, predicate := range []string{"${steps.reviews.outputs.count == 0}", "${steps.reviews.outputs.count < 1}", "${vars.post_review == 'true'}", "${steps.reviews.outputs.count == 0 && vars.post_review == 'true'}"} {
		got, err := EvaluatePredicate(predicate, context)
		if err != nil {
			t.Fatalf("%s failed: %v", predicate, err)
		}
		if !got {
			t.Fatalf("expected %s to evaluate true", predicate)
		}
	}
	got, err := EvaluatePredicate("${steps.reviews.outputs.count > 0}", context)
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Fatal("expected predicate to evaluate false")
	}
}

func TestResolveExpressionArrayIndex(t *testing.T) {
	context := map[string]interface{}{
		"steps": map[string]interface{}{
			"latest_pr": map[string]interface{}{
				"outputs": map[string]interface{}{
					"pull_requests": []interface{}{
						map[string]interface{}{"number": float64(123)},
					},
				},
			},
		},
	}
	got, err := ResolveExpression("steps.latest_pr.outputs.pull_requests.0.number", context)
	if err != nil {
		t.Fatal(err)
	}
	if got != float64(123) {
		t.Fatalf("expected PR number, got %#v", got)
	}
}

func TestInterpolateStringMissingValue(t *testing.T) {
	_, err := InterpolateString("hello ${input.missing}", map[string]interface{}{"input": map[string]interface{}{}})
	if err == nil {
		t.Fatal("expected missing expression value to fail")
	}
}
