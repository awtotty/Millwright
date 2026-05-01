package millwright

import (
	"embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

//go:embed schemas/*.schema.json
var schemaFS embed.FS

// FindRepoFile walks up from the current working directory to find a file.
// Used for development and for locating artifacts relative to the repo root.
func FindRepoFile(rel string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(wd, rel)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			break
		}
		wd = parent
	}
	return "", fmt.Errorf("could not find %s from current directory — if running outside the repo, ensure the path is absolute", rel)
}

// openSchema opens a schema file, using embedded schemas first and falling
// back to FindRepoFile for development overrides.
func openSchema(name string) (io.ReadCloser, error) {
	// Try embedded schemas first.
	f, err := schemaFS.Open("schemas/" + name)
	if err == nil {
		return f, nil
	}
	// Fall back to filesystem (allows development overrides).
	path, pathErr := FindRepoFile("protocol/schemas/" + name)
	if pathErr != nil {
		return nil, fmt.Errorf("schema %s not found in embedded schemas or filesystem: embedded: %v; filesystem: %v", name, err, pathErr)
	}
	return os.Open(path)
}
