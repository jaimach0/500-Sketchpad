package rustclient

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidatedEngine(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, engineName())
	if err := os.WriteFile(p, nil, 0700); err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil || validatedEngine(dir, p) != resolved {
		t.Fatal("expected to resolve the installed engine")
	}
	if validatedEngine(dir, engineName()) != "" || validatedEngine(dir, dir) != "" {
		t.Fatal("accepted relative path or directory")
	}
	alias := filepath.Join(t.TempDir(), engineName())
	if err := os.Symlink(p, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if validatedEngine(filepath.Dir(alias), alias) != "" {
		t.Fatal("accepted a link outside the configured engine root")
	}
}

func TestRunBinUnknownOperation(t *testing.T) {
	if _, err := runBin("unknown", nil); err == nil || err.Error() != "unknown Rust engine operation" {
		t.Fatalf("unexpected result for unsupported operation: %v", err)
	}
}
