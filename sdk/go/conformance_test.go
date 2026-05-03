package millwright

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type conformanceExpected struct {
	Fixtures []struct {
		Path           string `json:"path"`
		Kind           string `json:"kind"`
		Valid          bool   `json:"valid"`
		NormalizedPath string `json:"normalized_path"`
		ErrorCode      string `json:"error_code"`
		ErrorContains  string `json:"error_contains"`
	} `json:"fixtures"`
}

func TestConformanceFixtures(t *testing.T) {
	expectedPath, err := FindRepoFile("protocol/conformance/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := osReadFile(expectedPath)
	if err != nil {
		t.Fatal(err)
	}
	var expected conformanceExpected
	if err := json.Unmarshal(data, &expected); err != nil {
		t.Fatalf("parse expected.json: %v", err)
	}
	base := filepath.Dir(expectedPath)

	for _, fixture := range expected.Fixtures {
		fixture := fixture
		t.Run(fixture.Path, func(t *testing.T) {
			path := filepath.Join(base, fixture.Path)
			artifact, err := LoadArtifact(path)
			if err != nil {
				t.Fatalf("load fixture: %v", err)
			}
			artifact = NormalizeArtifact(artifact)
			kind, err := Kind(artifact)
			if err != nil {
				t.Fatalf("kind: %v", err)
			}
			if kind != fixture.Kind {
				t.Fatalf("kind mismatch: got %q want %q", kind, fixture.Kind)
			}
			err = ValidateArtifact(artifact)
			if fixture.Valid && err != nil {
				t.Fatalf("expected valid fixture, got error: %v", err)
			}
			if !fixture.Valid && err == nil {
				t.Fatalf("expected invalid fixture to fail validation")
			}
			if fixture.Valid && fixture.NormalizedPath != "" {
				normalizedPath := filepath.Join(base, fixture.NormalizedPath)
				expectedNormalized, err := LoadArtifact(normalizedPath)
				if err != nil {
					t.Fatalf("load normalized fixture: %v", err)
				}
				expectedNormalized = NormalizeArtifact(expectedNormalized)
				gotBytes, err := MarshalCanonical(artifact)
				if err != nil {
					t.Fatalf("marshal normalized artifact: %v", err)
				}
				wantBytes, err := MarshalCanonical(expectedNormalized)
				if err != nil {
					t.Fatalf("marshal expected normalized artifact: %v", err)
				}
				if string(gotBytes) != string(wantBytes) {
					t.Fatalf("normalized artifact mismatch for %s", fixture.Path)
				}
			}
			if !fixture.Valid && err != nil {
				if fixture.ErrorCode != "" {
					cliErr := ErrorFromValidation(err)
					if cliErr.Code != fixture.ErrorCode {
						t.Fatalf("expected error code %q, got %q (err=%v)", fixture.ErrorCode, cliErr.Code, err)
					}
				}
				if fixture.ErrorContains != "" && !strings.Contains(err.Error(), fixture.ErrorContains) {
					t.Fatalf("expected error to contain %q, got: %v", fixture.ErrorContains, err)
				}
			}
		})
	}
}

// indirection for tests
var osReadFile = func(path string) ([]byte, error) {
	return os.ReadFile(path)
}
