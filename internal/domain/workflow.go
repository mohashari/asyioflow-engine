package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type WorkflowStep struct {
	Name      string         `json:"name"`
	JobType   string         `json:"job_type"`
	Payload   map[string]any `json:"payload,omitempty"`
	DependsOn []string       `json:"depends_on,omitempty"`
}

type Workflow struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Steps     []WorkflowStep `json:"steps"`
	CreatedAt time.Time      `json:"created_at"`
}

func NewWorkflow(name string) (*Workflow, error) {
	if name == "" {
		return nil, errors.New("workflow name cannot be empty")
	}
	return &Workflow{
		ID:        uuid.New().String(),
		Name:      name,
		Steps:     []WorkflowStep{},
		CreatedAt: time.Now().UTC(),
	}, nil
}

func (w *Workflow) AddStep(name, jobType string, dependsOn []string) {
	w.Steps = append(w.Steps, WorkflowStep{
		Name:      name,
		JobType:   jobType,
		DependsOn: dependsOn,
	})
}

func (w *Workflow) Validate() error {
	// Validate no duplicate step names
	seen := make(map[string]bool, len(w.Steps))
	for _, s := range w.Steps {
		if seen[s.Name] {
			return fmt.Errorf("duplicate step name %q in workflow", s.Name)
		}
		seen[s.Name] = true
	}

	// Validate all dependency references point to existing steps
	stepNames := make(map[string]bool, len(w.Steps))
	for _, s := range w.Steps {
		stepNames[s.Name] = true
	}
	for _, s := range w.Steps {
		for _, dep := range s.DependsOn {
			if !stepNames[dep] {
				return fmt.Errorf("step %q depends on unknown step %q", s.Name, dep)
			}
		}
	}

	index := map[string]int{}
	for i, s := range w.Steps {
		index[s.Name] = i
	}

	visited := map[string]bool{}
	inStack := map[string]bool{}

	var dfs func(name string) bool
	dfs = func(name string) bool {
		visited[name] = true
		inStack[name] = true
		i, ok := index[name]
		if !ok {
			return false
		}
		for _, dep := range w.Steps[i].DependsOn {
			if !visited[dep] {
				if dfs(dep) {
					return true
				}
			} else if inStack[dep] {
				return true
			}
		}
		inStack[name] = false
		return false
	}

	for _, s := range w.Steps {
		if !visited[s.Name] {
			if dfs(s.Name) {
				return errors.New("cyclic dependency detected in workflow")
			}
		}
	}
	return nil
}

func (w *Workflow) RunnableSteps(completed map[string]bool) []WorkflowStep {
	var runnable []WorkflowStep
	for _, step := range w.Steps {
		if completed[step.Name] {
			continue
		}
		allDone := true
		for _, dep := range step.DependsOn {
			if !completed[dep] {
				allDone = false
				break
			}
		}
		if allDone {
			runnable = append(runnable, step)
		}
	}
	return runnable
}
