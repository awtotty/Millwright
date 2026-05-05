package execution

import (
	"testing"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

func TestScheduleWorkflowDefaultNeedsPreviousStep(t *testing.T) {
	ordered, err := ScheduleWorkflow([]interface{}{
		stepForSchedule("a"),
		stepForSchedule("b"),
		stepForSchedule("c"),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertStepOrder(t, ordered, []string{"a", "b", "c"})
}

func TestScheduleWorkflowExplicitNeedsOutOfOrder(t *testing.T) {
	ordered, err := ScheduleWorkflow([]interface{}{
		stepForScheduleWithNeeds("third", []interface{}{"second"}),
		stepForScheduleWithNeeds("first", []interface{}{}),
		stepForScheduleWithNeeds("second", []interface{}{"first"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertStepOrder(t, ordered, []string{"first", "second", "third"})
}

func TestScheduleWorkflowNeedsEmptyMeansNoDependency(t *testing.T) {
	ordered, err := ScheduleWorkflow([]interface{}{
		stepForSchedule("a"),
		stepForScheduleWithNeeds("b", []interface{}{}),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertStepOrder(t, ordered, []string{"a", "b"})
}

func TestScheduleWorkflowUnknownDependencyFails(t *testing.T) {
	_, err := ScheduleWorkflow([]interface{}{
		stepForScheduleWithNeeds("a", []interface{}{"missing"}),
	})
	if err == nil {
		t.Fatal("expected unknown dependency failure")
	}
}

func TestScheduleWorkflowDuplicateStepIDFails(t *testing.T) {
	_, err := ScheduleWorkflow([]interface{}{
		stepForSchedule("a"),
		stepForSchedule("a"),
	})
	if err == nil {
		t.Fatal("expected duplicate step id failure")
	}
}

func TestScheduleWorkflowCycleFails(t *testing.T) {
	_, err := ScheduleWorkflow([]interface{}{
		stepForScheduleWithNeeds("a", []interface{}{"b"}),
		stepForScheduleWithNeeds("b", []interface{}{"a"}),
	})
	if err == nil {
		t.Fatal("expected cycle failure")
	}
}

func stepForSchedule(id string) map[string]interface{} {
	return map[string]interface{}{"id": id, "uses": "shell.exec"}
}

func stepForScheduleWithNeeds(id string, needs []interface{}) map[string]interface{} {
	return map[string]interface{}{"id": id, "uses": "shell.exec", "needs": needs}
}

func assertStepOrder(t *testing.T, ordered []ScheduledStep, want []string) {
	t.Helper()
	if len(ordered) != len(want) {
		t.Fatalf("expected %d steps, got %d", len(want), len(ordered))
	}
	for i, wantID := range want {
		if got := millwright.StepString(ordered[i].Step, "id"); got != wantID {
			t.Fatalf("step %d: expected %s, got %s", i, wantID, got)
		}
	}
}
