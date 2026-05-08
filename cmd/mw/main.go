package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	millwright "github.com/millwright-run/millwright/sdk/go"
	"github.com/millwright-run/millwright/sdk/go/adapters/temporal"
	"github.com/millwright-run/millwright/sdk/go/execution"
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
		options := execution.RunOptions{}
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
		blueprint, factory, blueprintPath, err := execution.LoadRunnableArtifact(target)
		if err != nil {
			return err
		}
		result, err := runTemporalRequest(target, blueprintPath, blueprint, factory, options.InputJSON, providerFiles, providerDirs, verbose, temporalConfigFromFactory(factory))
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
		result, err := execution.Doctor(args[1])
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
		result, err := execution.Lint(lintArgs[0])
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
	case "test-bundle":
		testArgs := args[1:]
		jsonOutput := false
		if len(testArgs) > 0 && testArgs[0] == "--json" {
			jsonOutput = true
			testArgs = testArgs[1:]
		}
		if len(testArgs) != 1 {
			return fmt.Errorf("usage: mw test-bundle [--json] <bundle-dir>")
		}
		result, err := execution.TestBundle(testArgs[0])
		if err != nil {
			return err
		}
		if jsonOutput {
			payload, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(payload))
		} else {
			fmt.Printf("bundle: %s\n", result.BundleDir)
			for _, c := range result.Checks {
				fmt.Printf("ok: %s\n", c)
			}
			if len(result.Scenarios) == 0 {
				fmt.Println("note: no scenario fixtures found under tests/")
			}
			for _, s := range result.Scenarios {
				if s.Valid {
					fmt.Printf("ok: scenario %s (%s)\n", s.Name, s.File)
				} else {
					fmt.Printf("error: scenario %s (%s): %s\n", s.Name, s.File, s.Error)
				}
			}
		}
		for _, s := range result.Scenarios {
			if !s.Valid {
				return fmt.Errorf("test-bundle failed: invalid scenario fixtures")
			}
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
  mw test-bundle [--json] <bundle-dir>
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
  mw test-bundle /workspace/.millwright/bundles/linear-planned-to-pr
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
		return temporal.RunWorker(context.Background(), cfg)
	case "run":
		cfg, rem, err := parseTemporalFlags(args[1:])
		if err != nil {
			return err
		}
		runOptions := execution.RunOptions{}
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
		blueprint, factory, blueprintPath, err := execution.LoadRunnableArtifact(target)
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

func runTemporalRequest(target, blueprintPath string, blueprint, factory map[string]interface{}, inputJSON string, providerFiles, providerDirs []string, verbose bool, cfg temporal.Config) (temporal.RunResult, error) {
	req := temporal.RunRequest{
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
	return temporal.RunLocal(ctx, cfg, req)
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

func temporalConfigFromFactory(factory map[string]interface{}) temporal.Config {
	cfg := temporal.DefaultConfig()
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

func parseTemporalFlags(args []string) (temporal.Config, []string, error) {
	cfg := temporal.DefaultConfig()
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
