package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	millwright "github.com/millwright-run/millwright/sdk/go"
	"github.com/millwright-run/millwright/sdk/go/runner"
	"github.com/millwright-run/millwright/sdk/go/temporaladapter"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "validate":
		jsonOutput := false
		validateArgs := args[1:]
		if len(validateArgs) > 0 && validateArgs[0] == "--json" {
			jsonOutput = true
			validateArgs = validateArgs[1:]
		}
		if len(validateArgs) != 1 {
			return fmt.Errorf("usage: mw validate [--json] <artifact>")
		}
		return millwright.ValidateCommandWithOptions(validateArgs[0], millwright.ValidateOptions{JSON: jsonOutput})
	case "normalize":
		normalizeArgs := args[1:]
		options := millwright.NormalizeOptions{}
		for len(normalizeArgs) > 0 && len(normalizeArgs[0]) > 0 && normalizeArgs[0][0] == '-' {
			switch normalizeArgs[0] {
			case "--check":
				options.Check = true
			case "--write":
				options.Write = true
			case "--json":
				options.JSON = true
			default:
				return fmt.Errorf("unknown normalize flag %q", normalizeArgs[0])
			}
			normalizeArgs = normalizeArgs[1:]
		}
		if len(normalizeArgs) != 1 {
			return fmt.Errorf("usage: mw normalize [--check|--write] [--json] <artifact>")
		}
		return millwright.NormalizeCommandWithOptions(normalizeArgs[0], options)
	case "inspect":
		inspectArgs := args[1:]
		options := millwright.InspectOptions{}
		if len(inspectArgs) > 0 && inspectArgs[0] == "--json" {
			options.JSON = true
			inspectArgs = inspectArgs[1:]
		}
		if len(inspectArgs) != 1 {
			return fmt.Errorf("usage: mw inspect [--json] <artifact>")
		}
		return millwright.InspectCommand(inspectArgs[0], options)
	case "run":
		runArgs := args[1:]
		options := runner.RunOptions{}
		providerFiles := []string{}
		providerDirs := []string{}
		verbose := false
		for len(runArgs) > 0 && len(runArgs[0]) > 0 && runArgs[0][0] == '-' {
			switch runArgs[0] {
			case "--input":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--verbose] <blueprint-or-factory-or-dir>")
				}
				options.InputJSON = runArgs[1]
				runArgs = runArgs[2:]
				continue
			case "--provider":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--verbose] <blueprint-or-factory-or-dir>")
				}
				providerFiles = append(providerFiles, runArgs[1])
				runArgs = runArgs[2:]
				continue
			case "--providers-dir":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--verbose] <blueprint-or-factory-or-dir>")
				}
				providerDirs = append(providerDirs, runArgs[1])
				runArgs = runArgs[2:]
				continue
			case "--verbose":
				verbose = true
				runArgs = runArgs[1:]
				continue
			default:
				return fmt.Errorf("unknown run flag %q", runArgs[0])
			}
		}
		if len(runArgs) != 1 {
			return fmt.Errorf("usage: mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--verbose] <blueprint-or-factory-or-dir>")
		}
		target, err := resolveRunTarget(runArgs[0])
		if err != nil {
			return err
		}
		if options.InputJSON == "" {
			defaultInputJSON, err := resolveDefaultInputJSON(target)
			if err != nil {
				return err
			}
			options.InputJSON = defaultInputJSON
		}
		blueprint, factory, blueprintPath, err := runner.LoadRunnableArtifact(target)
		if err != nil {
			return err
		}
		if runtimeTarget(factory) == "temporal" {
			result, err := runTemporalRequest(target, blueprintPath, blueprint, factory, options.InputJSON, providerFiles, providerDirs, verbose, temporalConfigFromFactory(factory))
			if err != nil {
				return err
			}
			printRunResult(result.RunDir, result.Phase, result.Output)
			return nil
		}
		localRunner := runner.NewLocalRunner()
		for _, dir := range providerDirs {
			if err := localRunner.RegisterProvidersDir(dir); err != nil {
				return err
			}
		}
		for _, file := range providerFiles {
			if err := localRunner.RegisterProviderFile(file); err != nil {
				return err
			}
		}
		options.Verbose = verbose
		if verbose {
			options.StepFunc = runner.VerboseStepLogger(os.Stderr)
		} else {
			options.StepFunc = runner.StepLogger(os.Stderr)
		}
		result, err := localRunner.RunFile(target, options)
		if err != nil {
			return err
		}
		printRunResult(result.RunDir, result.Phase, result.Output)
		return nil
	case "schema":
		if len(args) != 2 {
			return fmt.Errorf("usage: mw schema <Blueprint|Factory|Provider|Run|shared>")
		}
		return millwright.SchemaCommand(args[1])
	case "doctor":
		if len(args) != 2 {
			return fmt.Errorf("usage: mw doctor <factory-or-dir>")
		}
		result, err := runner.Doctor(args[1])
		if err != nil {
			return err
		}
		for _, check := range result.Checks {
			fmt.Printf("ok: %s\n", check)
		}
		return nil
	case "lint":
		lintArgs := args[1:]
		jsonOutput := false
		if len(lintArgs) > 0 && lintArgs[0] == "--json" {
			jsonOutput = true
			lintArgs = lintArgs[1:]
		}
		if len(lintArgs) != 1 {
			return fmt.Errorf("usage: mw lint [--json] <artifact-or-dir>")
		}
		result, err := runner.Lint(lintArgs[0])
		if err != nil {
			return err
		}
		if jsonOutput {
			payload, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(payload))
			if len(result.Errors) > 0 {
				return fmt.Errorf("lint failed with %d error(s)", len(result.Errors))
			}
			return nil
		}
		if len(result.Errors) == 0 && len(result.Warnings) == 0 {
			fmt.Println("ok: no lint issues")
			return nil
		}
		for _, w := range result.Warnings {
			fmt.Printf("warn [%s]: %s\n", w.Code, w.Message)
		}
		for _, e := range result.Errors {
			fmt.Printf("error [%s]: %s\n", e.Code, e.Message)
		}
		if len(result.Errors) > 0 {
			return fmt.Errorf("lint failed with %d error(s)", len(result.Errors))
		}
		return nil
	case "temporal":
		return runTemporal(args[1:])
	case "help", "--help", "-h":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func resolveRunTarget(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("run target not found: %s", path)
		}
		return "", err
	}
	if !info.IsDir() {
		return path, nil
	}

	factoryPath := filepath.Join(path, "factory.mw.json")
	if info, err := os.Stat(factoryPath); err == nil && !info.IsDir() {
		return factoryPath, nil
	}
	blueprintPath := filepath.Join(path, "blueprint.mw.json")
	if info, err := os.Stat(blueprintPath); err == nil && !info.IsDir() {
		return blueprintPath, nil
	}

	return "", fmt.Errorf("directory run target must contain factory.mw.json or blueprint.mw.json: %s", path)
}

func resolveDefaultInputJSON(target string) (string, error) {
	dir := filepath.Dir(target)
	candidates := []string{"input.json", "input.sample.json"}
	for _, name := range candidates {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", err
		}
		if info.IsDir() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	return "", nil
}

func printUsage() {
	fmt.Println(`mw protocol CLI

Usage:
  mw validate [--json] <artifact>
  mw normalize [--check|--write] [--json] <artifact>
  mw inspect [--json] <artifact>
  mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--verbose] <blueprint-or-factory-or-dir>
    (if --input is omitted, mw loads input.json or input.sample.json next to the artifact when present)
  mw schema <Blueprint|Factory|Provider|Run|shared>
  mw doctor <factory-or-dir>
  mw lint [--json] <artifact-or-dir>
  mw temporal worker [--address <host:port>] [--namespace <ns>] [--task-queue <name>]
  mw temporal run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--verbose] [--address <host:port>] [--namespace <ns>] [--task-queue <name>] <blueprint-or-factory-or-dir>

Examples:
  mw validate examples/hello-shell/blueprint.mw.json
  mw validate --json examples/hello-shell/blueprint.mw.json
  mw normalize examples/hello-shell/blueprint.mw.json
  mw normalize --check --json examples/hello-shell/blueprint.mw.json
  mw normalize --write examples/hello-shell/blueprint.mw.json
  mw inspect examples/hello-shell/factory.mw.json
  mw inspect --json examples/hello-output/blueprint.mw.json
  mw run examples/hello-shell/blueprint.mw.json
  mw run --input '{"name":"millwright"}' examples/hello-input/blueprint.mw.json
  mw run examples/command-provider-echo/factory.mw.json
  mw run --verbose examples/hello-shell
  mw doctor examples/command-provider-echo
  mw lint /workspace/.millwright/bundles/pr-review-sweep
  mw schema Blueprint
  mw temporal worker --task-queue millwright-local
  mw temporal run --task-queue millwright-local ./.millwright/bundles/local-feature-fix-loop`)
}

func runTemporal(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: mw temporal <worker|run>")
	}
	switch args[0] {
	case "worker":
		cfg, rem, err := parseTemporalFlags(args[1:])
		if err != nil {
			return err
		}
		if len(rem) != 0 {
			return fmt.Errorf("usage: mw temporal worker [--address <host:port>] [--namespace <ns>] [--task-queue <name>]")
		}
		fmt.Fprintf(os.Stderr, "starting temporal worker address=%s namespace=%s task_queue=%s\n", cfg.Address, cfg.Namespace, cfg.TaskQueue)
		return temporaladapter.RunWorker(context.Background(), cfg)
	case "run":
		cfg, rem, err := parseTemporalFlags(args[1:])
		if err != nil {
			return err
		}
		runOptions := runner.RunOptions{}
		providerFiles := []string{}
		providerDirs := []string{}
		verbose := false
		for len(rem) > 0 && len(rem[0]) > 0 && rem[0][0] == '-' {
			switch rem[0] {
			case "--input":
				if len(rem) < 2 {
					return fmt.Errorf("usage: mw temporal run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--address <host:port>] [--namespace <ns>] [--task-queue <name>] <blueprint-or-factory-or-dir>")
				}
				runOptions.InputJSON = rem[1]
				rem = rem[2:]
			case "--provider":
				if len(rem) < 2 {
					return fmt.Errorf("usage: mw temporal run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--address <host:port>] [--namespace <ns>] [--task-queue <name>] <blueprint-or-factory-or-dir>")
				}
				providerFiles = append(providerFiles, rem[1])
				rem = rem[2:]
			case "--providers-dir":
				if len(rem) < 2 {
					return fmt.Errorf("usage: mw temporal run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--address <host:port>] [--namespace <ns>] [--task-queue <name>] <blueprint-or-factory-or-dir>")
				}
				providerDirs = append(providerDirs, rem[1])
				rem = rem[2:]
			case "--verbose":
				verbose = true
				rem = rem[1:]
			default:
				return fmt.Errorf("unknown temporal run flag %q", rem[0])
			}
		}
		if len(rem) != 1 {
			return fmt.Errorf("usage: mw temporal run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--address <host:port>] [--namespace <ns>] [--task-queue <name>] <blueprint-or-factory-or-dir>")
		}
		target, err := resolveRunTarget(rem[0])
		if err != nil {
			return err
		}
		if runOptions.InputJSON == "" {
			defaultInputJSON, err := resolveDefaultInputJSON(target)
			if err != nil {
				return err
			}
			runOptions.InputJSON = defaultInputJSON
		}
		blueprint, factory, blueprintPath, err := runner.LoadRunnableArtifact(target)
		if err != nil {
			return err
		}
		result, err := runTemporalRequest(target, blueprintPath, blueprint, factory, runOptions.InputJSON, providerFiles, providerDirs, verbose, cfg)
		if err != nil {
			return err
		}
		fmt.Printf("started temporal workflow: %s\n", result.WorkflowID)
		printRunResult(result.RunDir, result.Phase, result.Output)
		return nil
	default:
		return fmt.Errorf("usage: mw temporal <worker|run>")
	}
}

func runTemporalRequest(target, blueprintPath string, blueprint, factory map[string]interface{}, inputJSON string, providerFiles, providerDirs []string, verbose bool, cfg temporaladapter.Config) (temporaladapter.RunResult, error) {
	req := temporaladapter.RunRequest{
		ArtifactPath:  target,
		BlueprintPath: blueprintPath,
		Blueprint:     blueprint,
		Factory:       factory,
		InputJSON:     inputJSON,
		ProviderFiles: providerFiles,
		ProviderDirs:  providerDirs,
		Verbose:       verbose,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()
	return temporaladapter.RunLocal(ctx, cfg, req)
}

func printRunResult(runDir, phase string, output map[string]interface{}) {
	if phase == "succeeded" {
		fmt.Printf("run succeeded: %s\n", runDir)
	} else if phase != "" {
		fmt.Printf("run %s: %s\n", phase, runDir)
	} else {
		fmt.Printf("created run: %s\n", runDir)
	}
	if output != nil && len(output) > 0 {
		outputJSON, _ := json.MarshalIndent(output, "  ", "  ")
		fmt.Printf("  output:\n  %s\n", string(outputJSON))
	}
}

func runtimeTarget(factory map[string]interface{}) string {
	if factory == nil {
		return "local"
	}
	spec, _ := factory["spec"].(map[string]interface{})
	runtime, _ := spec["runtime"].(map[string]interface{})
	target, _ := runtime["target"].(string)
	if target == "" {
		return "local"
	}
	return target
}

func temporalConfigFromFactory(factory map[string]interface{}) temporaladapter.Config {
	cfg := temporaladapter.DefaultConfig()
	if factory == nil {
		return cfg
	}
	spec, _ := factory["spec"].(map[string]interface{})
	runtime, _ := spec["runtime"].(map[string]interface{})
	if address, _ := runtime["address"].(string); address != "" {
		cfg.Address = address
	}
	if namespace, _ := runtime["namespace"].(string); namespace != "" {
		cfg.Namespace = namespace
	}
	if taskQueue, _ := runtime["task_queue"].(string); taskQueue != "" {
		cfg.TaskQueue = taskQueue
	}
	return cfg
}

func parseTemporalFlags(args []string) (temporaladapter.Config, []string, error) {
	cfg := temporaladapter.DefaultConfig()
	for len(args) > 0 && len(args[0]) > 0 && args[0][0] == '-' {
		switch args[0] {
		case "--address":
			if len(args) < 2 {
				return cfg, nil, fmt.Errorf("--address requires a value")
			}
			cfg.Address = args[1]
			args = args[2:]
		case "--namespace":
			if len(args) < 2 {
				return cfg, nil, fmt.Errorf("--namespace requires a value")
			}
			cfg.Namespace = args[1]
			args = args[2:]
		case "--task-queue":
			if len(args) < 2 {
				return cfg, nil, fmt.Errorf("--task-queue requires a value")
			}
			cfg.TaskQueue = args[1]
			args = args[2:]
		default:
			return cfg, args, nil
		}
	}
	return cfg, args, nil
}
