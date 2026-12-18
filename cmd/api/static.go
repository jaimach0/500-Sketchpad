package main

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	spaDir     = "frontend/dist"
	assetCache = "public, max-age=31536000, immutable"
)

// Pin each configured directory beneath the working directory. Opening a root
// by pathname alone would follow a symlink replacing the public directory itself.
func openPublicRoot(dir string) (*os.Root, error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	for part := range strings.SplitSeq(dir, "/") {
		child, err := root.OpenRoot(part)
		if err != nil {
			root.Close()
			return nil, err
		}
		entry, entryErr := root.Lstat(part)
		root.Close()
		opened, statErr := child.Stat(".")
		if entryErr != nil || statErr != nil || !os.SameFile(entry, opened) {
			child.Close()
			return nil, fs.ErrPermission
		}
		root = child
	}
	return root, nil
}

// URL.Path is already decoded. Validate its components rather than cleaning
// malformed paths into names that might select a different file.
func publicName(urlPath, prefix string) (string, bool) {
	name, ok := strings.CutPrefix(urlPath, prefix)
	if !ok || name == "." || strings.ContainsAny(name, "\\\x00") {
		return "", false
	}
	local, err := filepath.Localize(name)
	return local, err == nil
}

type publicFile struct {
	*os.File
	info fs.FileInfo
}

func openPublicFile(root *os.Root, name string) (*publicFile, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, fs.ErrNotExist
	}
	return &publicFile{f, info}, nil
}

func (f *publicFile) serve(w http.ResponseWriter, r *http.Request) {
	http.ServeContent(w, r, f.info.Name(), f.info.ModTime(), f.File)
}

func serveSPA(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	// ServeMux matches escaped segments. Keep the same public root when an
	// encoded slash in the mount prefix sends a request to the catch-all.
	switch {
	case strings.HasPrefix(path, "/assets/"):
		serveSPAAssets(w, r)
		return
	case strings.HasPrefix(path, "/static/"):
		serveStatic(w, r)
		return
	}

	var name string
	if path != "/" {
		var ok bool
		name, ok = publicName(strings.TrimSuffix(path, "/"), "/")
		if !ok {
			http.NotFound(w, r)
			return
		}
	}
	root, err := openPublicRoot(spaDir)
	if err != nil {
		serveLegacyFrontend(w, r)
		return
	}
	defer root.Close()
	index, err := openPublicFile(root, "index.html")
	if err != nil {
		serveLegacyFrontend(w, r)
		return
	}
	defer index.Close()
	if name != "" && name != "index.html" && !strings.HasSuffix(path, "/") {
		f, err := openPublicFile(root, name)
		if err == nil {
			defer f.Close()
			f.serve(w, r)
			return
		}
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			http.NotFound(w, r)
			return
		}
	}
	index.serve(w, r)
}

func serveLegacyFrontend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if root, err := openPublicRoot("static"); err == nil {
		defer root.Close()
		for _, name := range []string{"dashboard.html", "index.html"} {
			if f, err := openPublicFile(root, name); err == nil {
				defer f.Close()
				f.serve(w, r)
				return
			}
		}
	}
	jsonResponse(w, map[string]string{"message": "Frontend not found. Run: cd frontend && npm run build"})
}

func serveSPAAssets(w http.ResponseWriter, r *http.Request) {
	servePublicPath(w, r, "/assets/", spaDir+"/assets", assetCache)
}

func serveStatic(w http.ResponseWriter, r *http.Request) {
	servePublicPath(w, r, "/static/", "static", "")
}

func servePublicPath(w http.ResponseWriter, r *http.Request, prefix, dir, cache string) {
	name, ok := publicName(r.URL.Path, prefix)
	if !ok {
		http.NotFound(w, r)
		return
	}
	root, err := openPublicRoot(dir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	f, err := openPublicFile(root, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	if cache != "" {
		w.Header().Set("Cache-Control", cache)
	}
	f.serve(w, r)
}
