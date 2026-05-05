package execution

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDoctorFactoryDir(t *testing.T) {
	dir := t.TempDir()
	providersDir := filepath.Join(dir, "providers")
	if err := os.MkdirAll(providersDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(providersDir, "echo-provider.sh"), []byte("#!/usr/bin/env sh\ncat >/dev/null\nprintf '%s\\n' '{\"outputs\":{},\"artifacts\":{},\"logs\":\"ok\"}'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(providersDir, "echo.provider.mw.json"), map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Provider",
		"metadata":   map[string]interface{}{"name": "echo-provider"},
		"spec": map[string]interface{}{
			"implements": []interface{}{"test.echo"},
			"command":    map[string]interface{}{"command": "./echo-provider.sh"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(dir, "blueprint.mw.json"), map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Blueprint",
		"metadata":   map[string]interface{}{"name": "doctor-blueprint"},
		"spec": map[string]interface{}{
			"workflow": []interface{}{map[string]interface{}{"id": "step", "uses": "test.echo", "with": map[string]interface{}{}}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(dir, "factory.mw.json"), map[string]interface{}{
		"millwright": "0.1",
		"kind":       "Factory",
		"metadata":   map[string]interface{}{"name": "doctor-factory"},
		"spec": map[string]interface{}{
			"blueprint": map[string]interface{}{"ref": "./blueprint.mw.json"},
			"runtime":   map[string]interface{}{"target": "local"},
			"providers": map[string]interface{}{"test.echo": map[string]interface{}{"provider": "echo-provider"}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	result, err := Doctor(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Checks) == 0 {
		t.Fatal("expected doctor checks")
	}
}
