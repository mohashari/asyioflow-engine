package domain_test

import (
	"testing"

	"github.com/mohashari/asyioflow-engine/internal/domain"
)

func TestNewWorkflow_SetsDefaults(t *testing.T) {
	wf, err := domain.NewWorkflow("data-pipeline")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if wf.ID == "" {
		t.Error("expected non-empty ID")
	}
	if wf.Name != "data-pipeline" {
		t.Errorf("expected name 'data-pipeline', got %q", wf.Name)
	}
	if len(wf.Steps) != 0 {
		t.Errorf("expected empty steps, got %d", len(wf.Steps))
	}
}

func TestNewWorkflow_RejectsEmptyName(t *testing.T) {
	_, err := domain.NewWorkflow("")
	if err == nil {
		t.Error("expected error for empty workflow name")
	}
}

func TestWorkflow_AddStep_AddsInOrder(t *testing.T) {
	wf, _ := domain.NewWorkflow("pipeline")

	wf.AddStep("fetch", "fetch-data", nil)
	wf.AddStep("transform", "transform-data", nil)

	if len(wf.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(wf.Steps))
	}
	if wf.Steps[0].Name != "fetch" {
		t.Errorf("expected first step 'fetch', got %q", wf.Steps[0].Name)
	}
}

func TestWorkflow_AddStep_WithDependency(t *testing.T) {
	wf, _ := domain.NewWorkflow("pipeline")

	wf.AddStep("fetch", "fetch-data", nil)
	wf.AddStep("transform", "transform-data", []string{"fetch"})

	if len(wf.Steps[1].DependsOn) != 1 || wf.Steps[1].DependsOn[0] != "fetch" {
		t.Errorf("expected transform to depend on fetch")
	}
}

func TestWorkflow_Validate_DetectsCyclicDependency(t *testing.T) {
	wf, _ := domain.NewWorkflow("pipeline")
	wf.AddStep("a", "job-a", []string{"b"})
	wf.AddStep("b", "job-b", []string{"a"})

	if err := wf.Validate(); err == nil {
		t.Error("expected error for cyclic dependency")
	}
}

func TestWorkflow_Validate_PassesForValidDAG(t *testing.T) {
	wf, _ := domain.NewWorkflow("pipeline")
	wf.AddStep("fetch", "fetch-data", nil)
	wf.AddStep("transform", "transform-data", []string{"fetch"})
	wf.AddStep("load", "load-data", []string{"transform"})

	if err := wf.Validate(); err != nil {
		t.Errorf("unexpected error for valid DAG: %v", err)
	}
}

func TestWorkflow_Validate_RejectsDanglingDependency(t *testing.T) {
	wf, _ := domain.NewWorkflow("pipeline")
	wf.AddStep("transform", "job", []string{"nonexistent"})

	if err := wf.Validate(); err == nil {
		t.Error("expected error for dangling dependency reference")
	}
}

func TestWorkflow_Validate_RejectsDuplicateStepNames(t *testing.T) {
	wf, _ := domain.NewWorkflow("pipeline")
	wf.AddStep("fetch", "fetch-data", nil)
	wf.AddStep("fetch", "fetch-data-v2", nil)

	if err := wf.Validate(); err == nil {
		t.Error("expected error for duplicate step name")
	}
}

func TestWorkflow_RunnableSteps_ReturnsStepsWithSatisfiedDeps(t *testing.T) {
	wf, _ := domain.NewWorkflow("pipeline")
	wf.AddStep("fetch", "fetch-data", nil)
	wf.AddStep("transform", "transform-data", []string{"fetch"})

	runnable := wf.RunnableSteps(map[string]bool{})
	if len(runnable) != 1 || runnable[0].Name != "fetch" {
		t.Errorf("expected only 'fetch' to be runnable initially, got %v", runnable)
	}

	runnable2 := wf.RunnableSteps(map[string]bool{"fetch": true})
	if len(runnable2) != 1 || runnable2[0].Name != "transform" {
		t.Errorf("expected 'transform' to be runnable after fetch completes")
	}
}
