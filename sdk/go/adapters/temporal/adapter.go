package temporal

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/millwright-run/millwright/sdk/go/execution"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

const (
	RunFactoryWorkflowName  = "millwright.run_factory"
	PrepareRunActivityName  = "millwright.prepare_run"
	ExecuteStepActivityName = "millwright.execute_step"
	FailRunActivityName     = "millwright.fail_run"
	FinalizeRunActivityName = "millwright.finalize_run"
)

type Config struct {
	Address   string
	Namespace string
	TaskQueue string
}

func DefaultConfig() Config {
	return Config{Address: "localhost:7233", Namespace: "default", TaskQueue: "millwright-local"}
}

type RunRequest struct {
	ArtifactPath  string                 `json:"artifact_path"`
	BlueprintPath string                 `json:"blueprint_path"`
	Blueprint     map[string]interface{} `json:"blueprint"`
	Factory       map[string]interface{} `json:"factory,omitempty"`
	InputJSON     string                 `json:"input_json,omitempty"`
	ProviderFiles []string               `json:"provider_files,omitempty"`
	ProviderDirs  []string               `json:"provider_dirs,omitempty"`
	Verbose       bool                   `json:"verbose,omitempty"`
}

type ExecuteStepInput struct {
	ArtifactPath string                 `json:"artifact_path"`
	State        *PreparedState         `json:"state"`
	Step         map[string]interface{} `json:"step"`
	Verbose      bool                   `json:"verbose,omitempty"`
}

type RunResult struct {
	WorkflowID string                 `json:"workflow_id"`
	RunID      string                 `json:"run_id"`
	RunDir     string                 `json:"run_dir"`
	Phase      string                 `json:"phase"`
	Output     map[string]interface{} `json:"output,omitempty"`
}

type workflowResult struct {
	RunDir string                 `json:"run_dir"`
	Phase  string                 `json:"phase"`
	Output map[string]interface{} `json:"output,omitempty"`
}

func RunWorker(ctx context.Context, cfg Config) error {
	c, err := client.Dial(client.Options{HostPort: cfg.Address, Namespace: cfg.Namespace})
	if err != nil {
		return err
	}
	defer c.Close()

	w := worker.New(c, cfg.TaskQueue, worker.Options{})
	a := &Activities{}
	w.RegisterWorkflowWithOptions(RunFactoryWorkflow, workflow.RegisterOptions{Name: RunFactoryWorkflowName})
	w.RegisterActivityWithOptions(a.PrepareRun, activity.RegisterOptions{Name: PrepareRunActivityName})
	w.RegisterActivityWithOptions(a.ExecuteStep, activity.RegisterOptions{Name: ExecuteStepActivityName})
	w.RegisterActivityWithOptions(a.FailRun, activity.RegisterOptions{Name: FailRunActivityName})
	w.RegisterActivityWithOptions(a.FinalizeRun, activity.RegisterOptions{Name: FinalizeRunActivityName})
	if err := w.Start(); err != nil {
		return err
	}
	defer w.Stop()
	<-ctx.Done()
	return nil
}

func RunLocal(ctx context.Context, cfg Config, req RunRequest) (RunResult, error) {
	cleanup, err := EnsureLocalRuntime(ctx, cfg)
	if err != nil {
		return RunResult{}, err
	}
	defer cleanup()
	return Run(ctx, cfg, req)
}

func EnsureLocalRuntime(ctx context.Context, cfg Config) (func(), error) {
	cleanupFns := []func(){}
	cleanup := func() {
		for i := len(cleanupFns) - 1; i >= 0; i-- {
			cleanupFns[i]()
		}
	}
	if !temporalPortReachable(cfg.Address) {
		if !isLocalAddress(cfg.Address) {
			return cleanup, fmt.Errorf("temporal server is not reachable at %s", cfg.Address)
		}
		serverCtx, cancelServer := context.WithCancel(ctx)
		cmd := exec.CommandContext(serverCtx, "temporal", "server", "start-dev")
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			cancelServer()
			return cleanup, fmt.Errorf("start temporal dev server: %w", err)
		}
		cleanupFns = append(cleanupFns, func() {
			cancelServer()
			_ = cmd.Wait()
		})
		if err := waitForTemporalPort(ctx, cfg.Address, 45*time.Second); err != nil {
			cleanup()
			return func() {}, err
		}
	}
	workerCtx, cancelWorker := context.WithCancel(ctx)
	workerErr := make(chan error, 1)
	go func() {
		workerErr <- RunWorker(workerCtx, cfg)
	}()
	cleanupFns = append(cleanupFns, cancelWorker)
	select {
	case err := <-workerErr:
		cleanup()
		if err == nil {
			err = fmt.Errorf("temporal worker exited before run started")
		}
		return func() {}, err
	case <-time.After(750 * time.Millisecond):
		return cleanup, nil
	case <-ctx.Done():
		cleanup()
		return func() {}, ctx.Err()
	}
}

func temporalPortReachable(address string) bool {
	conn, err := net.DialTimeout("tcp", address, 750*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func waitForTemporalPort(ctx context.Context, address string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if temporalPortReachable(address) {
			return nil
		}
		select {
		case <-time.After(500 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return fmt.Errorf("temporal dev server did not become reachable at %s within %s", address, timeout)
}

func isLocalAddress(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = address
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	return host == "" || host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func Run(ctx context.Context, cfg Config, req RunRequest) (RunResult, error) {
	c, err := client.Dial(client.Options{HostPort: cfg.Address, Namespace: cfg.Namespace})
	if err != nil {
		return RunResult{}, err
	}
	defer c.Close()

	workflowID := fmt.Sprintf("mw-%d", time.Now().UTC().UnixNano())
	we, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{ID: workflowID, TaskQueue: cfg.TaskQueue}, RunFactoryWorkflowName, req)
	if err != nil {
		return RunResult{}, err
	}
	var out workflowResult
	if err := we.Get(ctx, &out); err != nil {
		return RunResult{}, err
	}
	return RunResult{WorkflowID: we.GetID(), RunID: we.GetRunID(), RunDir: out.RunDir, Phase: out.Phase, Output: out.Output}, nil
}

func RunFactoryWorkflow(ctx workflow.Context, req RunRequest) (workflowResult, error) {
	base := workflow.ActivityOptions{StartToCloseTimeout: 24 * time.Hour, RetryPolicy: &temporal.RetryPolicy{MaximumAttempts: 1}}
	ctx = workflow.WithActivityOptions(ctx, base)

	var state *PreparedState
	if err := workflow.ExecuteActivity(ctx, PrepareRunActivityName, req).Get(ctx, &state); err != nil {
		return workflowResult{}, err
	}

	scheduled, err := execution.ScheduleWorkflow(state.Prepared.Workflow)
	if err != nil {
		return failRun(ctx, state, "WORKFLOW_SCHEDULE_FAILED", err.Error(), "")
	}

	for _, s := range scheduled {
		maxAttempts, delay := execution.StepRetry(s.Step)
		if maxAttempts > 1 && delay <= 0 {
			delay = time.Millisecond
		}
		stepCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
			StartToCloseTimeout: 24 * time.Hour,
			RetryPolicy: &temporal.RetryPolicy{
				MaximumAttempts: int32(maxAttempts),
				InitialInterval: delay,
			},
		})
		var stepOut *StepResult
		if err := workflow.ExecuteActivity(stepCtx, ExecuteStepActivityName, ExecuteStepInput{ArtifactPath: req.ArtifactPath, State: state, Step: s.Step, Verbose: req.Verbose}).Get(stepCtx, &stepOut); err != nil {
			return failRun(ctx, state, "STEP_FAILED", err.Error(), stepID(s.Step))
		}
		state.Prepared.Run = stepOut.Run
	}

	var out *workflowResult
	if err := workflow.ExecuteActivity(ctx, FinalizeRunActivityName, state).Get(ctx, &out); err != nil {
		return workflowResult{}, err
	}
	return *out, nil
}

func failRun(ctx workflow.Context, state *PreparedState, code, message, stepIDValue string) (workflowResult, error) {
	var out *workflowResult
	if err := workflow.ExecuteActivity(ctx, FailRunActivityName, FailRunInput{State: state, Code: code, Message: message, StepID: stepIDValue}).Get(ctx, &out); err != nil {
		return workflowResult{}, err
	}
	return *out, nil
}

func stepID(step map[string]interface{}) string {
	id, _ := step["id"].(string)
	return id
}
