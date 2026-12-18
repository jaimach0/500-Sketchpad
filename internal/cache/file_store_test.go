package cache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bighogz/Cursor-Vibes/internal/models"
)

func TestFileStoreUsesConfiguredRoot(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cache")
	t.Setenv("VIBES_DATA_DIR", dir)
	store := NewFileStore()
	if err := store.Save(&models.DashboardResult{AsOf: "2026-12-17"}); err != nil {
		t.Fatal(err)
	}
	got, ok := NewFileStore().Load(false)
	if !ok || got.AsOf != "2026-12-17" || store.LastUpdated() == nil {
		t.Fatal("snapshot or timestamp was not preserved on reopen")
	}
}

func TestFileStoreDoesNotFollowExternalLink(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIBES_DATA_DIR", dir)
	store := NewFileStore()
	other := filepath.Join(t.TempDir(), "snapshot.json")
	const old = `{"as_of":"older","_cached_at":"2026-01-01T00:00:00Z"}`
	if err := os.WriteFile(other, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(dir, dashboardFile)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, ok := store.Load(true); ok || store.LastUpdated() != nil {
		t.Fatal("cache read outside the configured root")
	}
	if err := store.Save(&models.DashboardResult{AsOf: "newer"}); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(other); err != nil || string(data) != old {
		t.Fatal("saving the cache modified an external file")
	}
	if got, ok := store.Load(true); !ok || got.AsOf != "newer" {
		t.Fatal("the new snapshot is not available")
	}
}
