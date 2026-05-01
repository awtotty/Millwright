package main

import (
	"encoding/json"
	"fmt"
	"os"

	millwright "github.com/millwright-run/millwright/sdk/go"
	"github.com/millwright-run/millwright/sdk/go/runner"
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
		for len(runArgs) > 0 && len(runArgs[0]) > 0 && runArgs[0][0] == '-' {
			switch runArgs[0] {
			case "--input":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>")
				}
				options.InputJSON = runArgs[1]
				runArgs = runArgs[2:]
				continue
			case "--provider":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>")
				}
				providerFiles = append(providerFiles, runArgs[1])
				runArgs = runArgs[2:]
				continue
			case "--providers-dir":
				if len(runArgs) < 2 {
					return fmt.Errorf("usage: mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>")
				}
				providerDirs = append(providerDirs, runArgs[1])
				runArgs = runArgs[2:]
				continue
			default:
				return fmt.Errorf("unknown run flag %q", runArgs[0])
			}
		}
		if len(runArgs) != 1 {
			return fmt.Errorf("usage: mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>")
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
		options.StepFunc = runner.StepLogger(os.Stderr)
		result, err := localRunner.RunFile(runArgs[0], options)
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
			return fmt.Errorf("usage: mw schema <Blueprint|Factory|Provider|Run|shared>")
		}
		return millwright.SchemaCommand(args[1])
	case "help", "--help", "-h":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage() {
	fmt.Println(`mw protocol CLI

Usage:
  mw validate [--json] <artifact>
  mw normalize [--check|--write] [--json] <artifact>
  mw inspect [--json] <artifact>
  mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>
  mw schema <Blueprint|Factory|Provider|Run|shared>

Examples:
  mw validate examples/hello-shell/hello-shell.mw.json
  mw validate --json examples/hello-shell/hello-shell.mw.json
  mw normalize examples/hello-shell/hello-shell.mw.json
  mw normalize --check --json examples/hello-shell/hello-shell.mw.json
  mw normalize --write examples/hello-shell/hello-shell.mw.json
  mw inspect examples/hello-shell/hello-shell.factory.mw.json
  mw inspect --json examples/hello-output/hello-output.mw.json
  mw run examples/hello-shell/hello-shell.mw.json
  mw run --input '{"name":"millwright"}' examples/hello-input/hello-input.mw.json
  mw run examples/command-provider-echo/echo.factory.mw.json
  mw schema Blueprint`)
}
