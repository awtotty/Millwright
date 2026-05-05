package execution

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

type DoctorResult struct {
	Checks []string
}

func Doctor(path string) (DoctorResult, error) {
	target, err := resolveDoctorTarget(path)
	if err != nil {
		return DoctorResult{}, err
	}
	artifact, err := millwright.LoadArtifact(target)
	if err != nil {
		return DoctorResult{}, err
	}
	artifact = millwright.NormalizeArtifact(artifact)
	if err := millwright.ValidateArtifact(artifact); err != nil {
		return DoctorResult{}, err
	}
	kind, err := millwright.Kind(artifact)
	if err != nil {
		return DoctorResult{}, err
	}
	if kind != "Factory" {
		return DoctorResult{}, fmt.Errorf("doctor expects a Factory artifact or directory containing factory.mw.json")
	}

	checks := []string{fmt.Sprintf("valid Factory: %s", target)}
	blueprintPath, err := resolveFactoryBlueprintRef(target, artifact)
	if err != nil {
		return DoctorResult{}, err
	}
	bp, err := millwright.LoadArtifact(blueprintPath)
	if err != nil {
		return DoctorResult{}, err
	}
	bp = millwright.NormalizeArtifact(bp)
	if err := millwright.ValidateArtifact(bp); err != nil {
		return DoctorResult{}, err
	}
	checks = append(checks, fmt.Sprintf("valid Blueprint: %s", blueprintPath))

	spec, _ := artifact["spec"].(map[string]interface{})
	for key, v := range extractSecrets(spec) {
		if strings.HasPrefix(v, "env.") {
			envName := strings.TrimPrefix(v, "env.")
			if strings.TrimSpace(os.Getenv(envName)) == "" {
				return DoctorResult{}, fmt.Errorf("missing required environment variable for secret %s: %s", key, envName)
			}
			checks = append(checks, fmt.Sprintf("secret env present: %s", envName))
		}
	}

	providersDir := filepath.Join(filepath.Dir(target), "providers")
	entries, _ := os.ReadDir(providersDir)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".provider.mw.json") {
			continue
		}
		providerPath := filepath.Join(providersDir, entry.Name())
		provider, err := millwright.LoadArtifact(providerPath)
		if err != nil {
			return DoctorResult{}, err
		}
		provider = millwright.NormalizeArtifact(provider)
		if err := millwright.ValidateArtifact(provider); err != nil {
			return DoctorResult{}, err
		}
		checks = append(checks, fmt.Sprintf("valid Provider: %s", providerPath))
		cmd := providerCommand(provider)
		if strings.TrimSpace(cmd) == "" {
			continue
		}
		if strings.HasPrefix(cmd, "./") {
			abs := filepath.Join(filepath.Dir(providerPath), cmd)
			if _, err := os.Stat(abs); err != nil {
				return DoctorResult{}, fmt.Errorf("provider command not found: %s", abs)
			}
			checks = append(checks, fmt.Sprintf("provider command present: %s", abs))
		} else {
			if _, err := exec.LookPath(cmd); err != nil {
				return DoctorResult{}, fmt.Errorf("provider command not found in PATH: %s", cmd)
			}
			checks = append(checks, fmt.Sprintf("provider command in PATH: %s", cmd))
		}
	}

	return DoctorResult{Checks: checks}, nil
}

func resolveDoctorTarget(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return path, nil
	}
	factoryPath := filepath.Join(path, "factory.mw.json")
	if info, err := os.Stat(factoryPath); err == nil && !info.IsDir() {
		return factoryPath, nil
	}
	return "", fmt.Errorf("doctor directory target must contain factory.mw.json: %s", path)
}

func extractSecrets(spec map[string]interface{}) map[string]string {
	out := map[string]string{}
	secrets, _ := spec["secrets"].(map[string]interface{})
	for k, v := range secrets {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}

func providerCommand(provider map[string]interface{}) string {
	spec, _ := provider["spec"].(map[string]interface{})
	cmd, _ := spec["command"].(map[string]interface{})
	command, _ := cmd["command"].(string)
	return command
}
