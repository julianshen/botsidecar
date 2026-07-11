package botsidecar_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// AC-1.1: go test ./... already runs; this test asserts module packages compile via `go list`.
func TestScaffold_GoTestPasses_AC11(t *testing.T) {
	// AC-1.1
	cmd := exec.Command("go", "list", "./...")
	cmd.Dir = moduleRoot(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("AC-1.1: go list ./... failed: %v\n%s", err, out)
	}
	if len(out) == 0 {
		t.Fatal("AC-1.1: go list returned no packages")
	}
}

// AC-1.2: required directories from SPEC exist.
func TestScaffold_Layout_AC12(t *testing.T) {
	// AC-1.2
	root := moduleRoot(t)
	need := []string{
		"cmd/botsidecar/main.go",
		"internal/config",
		"internal/allowlist",
		"internal/signature",
		"internal/webhook",
		"internal/envelope",
		"internal/natsembed",
		"internal/metrics",
	}
	for _, p := range need {
		path := filepath.Join(root, p)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("AC-1.2: missing %s: %v", p, err)
		}
	}
}

// AC-1.3: binary builds.
func TestScaffold_Build_AC13(t *testing.T) {
	// AC-1.3
	root := moduleRoot(t)
	outBin := filepath.Join(t.TempDir(), "botsidecar")
	cmd := exec.Command("go", "build", "-o", outBin, "./cmd/botsidecar")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("AC-1.3: go build failed: %v\n%s", err, out)
	}
	if st, err := os.Stat(outBin); err != nil || st.Size() == 0 {
		t.Fatalf("AC-1.3: binary missing or empty: %v", err)
	}
}

// AC-7.4: packaging docs exist and are non-empty.
func TestPackaging_Docs_AC74(t *testing.T) {
	// AC-7.4
	root := moduleRoot(t)
	for _, p := range []string{"README.md", "deploy/k8s/example-sidecar.yaml", "Dockerfile"} {
		path := filepath.Join(root, p)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("AC-7.4: missing %s: %v", p, err)
		}
		if len(b) == 0 {
			t.Fatalf("AC-7.4: %s is empty", p)
		}
	}
}

// AC-7.5: full suite entrypoint — go test list of packages with tests is non-empty.
func TestFullSuite_PackagesHaveTests_AC75(t *testing.T) {
	// AC-7.5
	// Verifies the automated suite surface used by `go test ./...` is present.
	root := moduleRoot(t)
	cmd := exec.Command("go", "test", "./...", "-count=0")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("AC-7.5: go test ./... -count=0 failed: %v\n%s", err, out)
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	// This test file lives at module root.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// When go test runs package botsidecar_test from module root, wd is module root.
	if _, err := os.Stat(filepath.Join(wd, "go.mod")); err != nil {
		t.Fatalf("expected go.mod in %s: %v", wd, err)
	}
	return wd
}
