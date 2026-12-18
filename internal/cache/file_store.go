package cache

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"time"

	"github.com/bighogz/Cursor-Vibes/internal/models"
)

const defaultMaxAgeHours = 24
const dashboardFile = "dashboard_cache.json"

// FileStore implements DashboardStore using a single JSON file on disk.
// Good for: single-node deployments, local dev, make demo.
type FileStore struct {
	dir    string // operator-configured cache root, never taken from an HTTP request
	maxAge time.Duration
}

func NewFileStore() *FileStore {
	dir := os.Getenv("VIBES_DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	return &FileStore{dir: dir, maxAge: defaultMaxAgeHours * time.Hour}
}

type fileEnvelope struct {
	models.DashboardResult
	CachedAt string `json:"_cached_at"`
}

func (fs *FileStore) read() ([]byte, error) {
	root, err := os.OpenRoot(fs.dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(dashboardFile)
}

func (fs *FileStore) Load(allowStale bool) (*models.DashboardResult, bool) {
	data, err := fs.read()
	if err != nil {
		return nil, false
	}
	var env fileEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, false
	}
	if env.CachedAt == "" {
		return nil, false
	}
	cachedAt := parseTime(env.CachedAt)
	if !allowStale && time.Since(cachedAt) > fs.maxAge {
		return nil, false
	}
	r := env.DashboardResult
	return &r, true
}

func (fs *FileStore) Save(data *models.DashboardResult) error {
	if err := os.MkdirAll(fs.dir, 0755); err != nil {
		return err
	}
	env := fileEnvelope{
		DashboardResult: *data,
		CachedAt:        time.Now().UTC().Format(time.RFC3339),
	}
	body, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(fs.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	// Publish by rename: never truncate the previous snapshot, and never write
	// through an existing link at the destination.
	tmp := ".dashboard-" + rand.Text()
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	_, writeErr := f.Write(body)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return root.Rename(tmp, dashboardFile)
}

func (fs *FileStore) LastUpdated() *time.Time {
	data, err := fs.read()
	if err != nil {
		return nil
	}
	var env struct {
		CachedAt string `json:"_cached_at"`
	}
	if err := json.Unmarshal(data, &env); err != nil || env.CachedAt == "" {
		return nil
	}
	t := parseTime(env.CachedAt)
	return &t
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t, _ = time.Parse("2006-01-02T15:04:05.999999", s)
	}
	return t
}
