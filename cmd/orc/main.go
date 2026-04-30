package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/orc-protocol/orc-protocol/orc"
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
			return fmt.Errorf("usage: orc validate [--json] <artifact>")
		}
		return orc.ValidateCommandWithOptions(validateArgs[0], orc.ValidateOptions{JSON: jsonOutput})
	case "normalize":
		normalizeArgs := args[1:]
		options := orc.NormalizeOptions{}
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
			return fmt.Errorf("usage: orc normalize [--check|--write] [--json] <artifact>")
		}
		return orc.NormalizeCommandWithOptions(normalizeArgs[0], options)
	case "inspect":
		inspectArgs := args[1:]
		options := orc.InspectOptions{}
		if len(inspectArgs) > 0 && inspectArgs[0] == "--json" {
			options.JSON = true
			inspectArgs = inspectArgs[1:]
		}
		if len(inspectArgs) != 1 {
			return fmt.Errorf("usage: orc inspect [--json] <artifact>")
		}
		return orc.InspectCommand(inspectArgs[0], options)
	case "run":
		runArgs := args[1:]
		options := orc.RunOptions{}
		providerFiles := []string{}
		providerDirs := []string{}
		for len(runArgs) > 0 && len(runArgs[0]) > 0 && runArgs[0][0] == '-' {
			switch runArgs[0] {
			case "--input":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: orc run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>")
				}
				options.InputJSON = runArgs[1]
				runArgs = runArgs[2:]
				continue
			case "--provider":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: orc run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>")
				}
				providerFiles = append(providerFiles, runArgs[1])
				runArgs = runArgs[2:]
				continue
			case "--providers-dir":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: orc run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>")
				}
				providerDirs = append(providerDirs, runArgs[1])
				runArgs = runArgs[2:]
				continue
			default:
				return fmt.Errorf("unknown run flag %q", runArgs[0])
			}
		}
		if len(runArgs) != 1 {
			return fmt.Errorf("usage: orc run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>")
		}
		runner := orc.NewLocalRunner()
		for _, dir := range providerDirs {
			if err := runner.RegisterProvidersDir(dir); err != nil {
				return err
			}
		}
		for _, file := range providerFiles {
			if err := runner.RegisterProviderFile(file); err != nil {
				return err
			}
		}
		options.StepFunc = func(event orc.StepEvent) {
			switch event.Phase {
			case "running":
				fmt.Fprintf(os.Stderr, "  RUN   %s %s\n", event.StepID, event.Uses)
			case "succeeded":
				fmt.Fprintf(os.Stderr, "  OK    %s %s (%s)\n", event.StepID, event.Uses, event.Duration.Round(time.Millisecond))
			case "failed":
				fmt.Fprintf(os.Stderr, "  FAIL  %s %s (%s): %s\n", event.StepID, event.Uses, event.Duration.Round(time.Millisecond), event.Error)
			case "skipped":
				fmt.Fprintf(os.Stderr, "  SKIP  %s %s\n", event.StepID, event.Uses)
			}
		}
		result, err := runner.RunFile(runArgs[0], options)
		if err != nil {
			return err
		}
		if result.Phase == "succeeded" {
			fmt.Printf("run succeeded: %s\n", result.RunDir)
		} else if result.Phase != "" {
			fmt.Printf("run %s: %s\n", result.Phase, result.RunDir)
		} else {
			fmt.Printf("created run: %s\n", result.RunDir)
		}
		if result.Output != nil && len(result.Output) > 0 {
			outputJSON, _ := json.MarshalIndent(result.Output, "  ", "  ")
			fmt.Printf("  output:\n  %s\n", string(outputJSON))
		}
		return nil
	case "schema":
		if len(args) != 2 {
			return fmt.Errorf("usage: orc schema <Blueprint|Factory|Provider|Run|shared>")
		}
		return orc.SchemaCommand(args[1])
	case "help", "--help", "-h":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage() {
	fmt.Println(`orc protocol CLI

Usage:
  orc validate [--json] <artifact>
  orc normalize [--check|--write] [--json] <artifact>
  orc inspect [--json] <artifact>
  orc run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>
  orc schema <Blueprint|Factory|Provider|Run|shared>

Examples:
  orc validate examples/hello-shell/hello-shell.orc.json
  orc validate --json examples/hello-shell/hello-shell.orc.json
  orc normalize examples/hello-shell/hello-shell.orc.json
  orc normalize --check --json examples/hello-shell/hello-shell.orc.json
  orc normalize --write examples/hello-shell/hello-shell.orc.json
  orc inspect examples/hello-shell/hello-shell.factory.orc.json
  orc inspect --json examples/hello-output/hello-output.orc.json
  orc run examples/hello-shell/hello-shell.orc.json
  orc run --input '{"name":"orc"}' examples/hello-input/hello-input.orc.json
  orc run examples/command-provider-echo/echo.factory.orc.json
  orc schema Blueprint`)
}
