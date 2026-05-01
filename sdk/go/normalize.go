package millwright

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type NormalizeOptions struct {
	Check bool
	Write bool
	JSON  bool
}

type NormalizeResult struct {
	OK         bool   `json:"ok"`
	Path       string `json:"path"`
	Normalized bool   `json:"normalized"`
	Message    string `json:"message,omitempty"`
}

func NormalizeCommand(path string) error {
	return NormalizeCommandWithOptions(path, NormalizeOptions{})
}

func NormalizeCommandWithOptions(path string, options NormalizeOptions) error {
	artifact, err := LoadArtifact(path)
	if err != nil {
		return err
	}
	artifact = NormalizeArtifact(artifact)
	data, err := MarshalCanonical(artifact)
	if err != nil {
		return err
	}
	data = append(data, '\n')

	if options.Check && options.Write {
		return fmt.Errorf("normalize --check and --write cannot be used together")
	}
	if options.Check {
		return checkNormalized(path, data, options)
	}
	if options.Write {
		return writeNormalized(path, data, options)
	}

	_, err = os.Stdout.Write(data)
	if err != nil {
		return fmt.Errorf("write normalized artifact: %w", err)
	}
	return nil
}

func checkNormalized(path string, normalized []byte, options NormalizeOptions) error {
	original, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	isNormalized := bytes.Equal(original, normalized)
	result := NormalizeResult{
		OK:         isNormalized,
		Path:       path,
		Normalized: isNormalized,
	}
	if isNormalized {
		result.Message = "Artifact is normalized."
	} else {
		result.Message = "Artifact is valid but not normalized."
	}

	if options.JSON {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		_, _ = os.Stdout.Write(append(data, '\n'))
	} else if isNormalized {
		fmt.Printf("normalized: %s\n", path)
	} else {
		fmt.Printf("not normalized: %s\n", path)
	}

	if !isNormalized {
		return errNormalizeCheckFailed
	}
	return nil
}

func writeNormalized(path string, normalized []byte, options NormalizeOptions) error {
	if strings.ToLower(filepath.Ext(path)) != ".json" {
		return fmt.Errorf("normalize --write only supports .json files because canonical artifacts are JSON; use `mw normalize %s > <artifact>.json`", path)
	}
	if err := os.WriteFile(path, normalized, 0644); err != nil {
		return err
	}
	result := NormalizeResult{
		OK:         true,
		Path:       path,
		Normalized: true,
		Message:    "Artifact normalized and written.",
	}
	if options.JSON {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		_, _ = os.Stdout.Write(append(data, '\n'))
	} else {
		fmt.Printf("wrote normalized artifact: %s\n", path)
	}
	return nil
}

var errNormalizeCheckFailed = fmt.Errorf("normalize check failed")
