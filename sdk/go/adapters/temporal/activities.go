package temporal

import (
	"fmt"
	"time"

	"github.com/millwright-run/millwright/sdk/go/execution"
)

type Activities struct{}

type PreparedState struct {
	Prepared      *execution.PreparedRun `json:"prepared"`
	ProviderFiles []string               `json:"provider_files,omitempty"`
	ProviderDirs  []string               `json:"provider_dirs,omitempty"`
}

type StepResult struct {
	Run map[string]interface{} `json:"run"`
}

type FailRunInput struct {
	State   *PreparedState `json:"state"`
	Code    string         `json:"code"`
	Message string         `json:"message"`
	StepID  string         `json:"step_id,omitempty"`
}

func (a *Activities) PrepareRun(req RunRequest) (*PreparedState, error) {
	prepared, err := execution.PrepareRunStateFromArtifacts(req.ArtifactPath, req.BlueprintPath, req.Blueprint, req.Factory, execution.RunOptions{InputJSON: req.InputJSON})
	if err != nil {
		return nil, err
	}
	status := prepared.Run["status"].(map[string]interface{})
	status["phase"] = "running"
	status["started_at"] = time.Now().UTC().Format(time.RFC3339)
	if err := execution.PersistPreparedRun(prepared); err != nil {
		return nil, err
	}
	return &PreparedState{Prepared: prepared, ProviderFiles: req.ProviderFiles, ProviderDirs: req.ProviderDirs}, nil
}

func (a *Activities) ExecuteStep(in ExecuteStepInput) (*StepResult, error) {
	if in.State == nil || in.State.Prepared == nil {
		return nil, fmt.Errorf("missing prepared state")
	}
	registry, err := execution.BuildProviderRegistry(in.ArtifactPath, in.State.ProviderDirs, in.State.ProviderFiles)
	if err != nil {
		return nil, err
	}
	if err := execution.ExecutePreparedStepOnce(in.State.Prepared, in.Step, nil, in.Verbose, registry); err != nil {
		_ = execution.PersistPreparedRun(in.State.Prepared)
		return &StepResult{Run: in.State.Prepared.Run}, err
	}
	if err := execution.PersistPreparedRun(in.State.Prepared); err != nil {
		return nil, err
	}
	return &StepResult{Run: in.State.Prepared.Run}, nil
}

func (a *Activities) FailRun(in FailRunInput) (*workflowResult, error) {
	if in.State == nil || in.State.Prepared == nil {
		return nil, fmt.Errorf("missing prepared state")
	}
	if err := execution.FailPreparedRun(in.State.Prepared, in.Code, in.Message, in.StepID); err != nil {
		return nil, err
	}
	return &workflowResult{RunDir: in.State.Prepared.RunDir, Phase: "failed"}, nil
}

func (a *Activities) FinalizeRun(state *PreparedState) (*workflowResult, error) {
	if state == nil || state.Prepared == nil {
		return nil, fmt.Errorf("missing prepared state")
	}
	output, err := execution.FinalizePreparedRun(state.Prepared)
	if err != nil {
		return nil, err
	}
	return &workflowResult{RunDir: state.Prepared.RunDir, Phase: "succeeded", Output: output}, nil
}
