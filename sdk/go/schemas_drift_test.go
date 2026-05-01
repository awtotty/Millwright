package millwright

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestEmbeddedSchemasMatchProtocolSchemas guards against drift between the
// canonical schemas at protocol/schemas/ and the package-local copy at
// sdk/go/schemas/ that go:embed pulls into the binary. go:embed paths must live
// under the package directory, so we keep two trees by hand and rely on this
// test to fail loudly when only one is updated.
func TestEmbeddedSchemasMatchProtocolSchemas(t *testing.T) {
	entries, err := schemaFS.ReadDir("schemas")
	if err != nil {
		t.Fatalf("read embedded schemas: %v", err)
	}
	repoRoot, err := FindRepoFile("protocol/schemas")
	if err != nil {
		t.Fatalf("locate protocol/schemas: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		embedded, err := schemaFS.ReadFile("schemas/" + name)
		if err != nil {
			t.Fatalf("read embedded %s: %v", name, err)
		}
		canonical, err := os.ReadFile(filepath.Join(repoRoot, name))
		if err != nil {
			t.Fatalf("read canonical %s: %v", name, err)
		}
		if !bytes.Equal(embedded, canonical) {
			t.Fatalf("schema %s drift: sdk/go/schemas/ and protocol/schemas/ differ. After editing protocol/schemas/, copy the same file to sdk/go/schemas/.", name)
		}
	}
}
