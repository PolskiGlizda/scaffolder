package tmpl

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// FetchTemplateSource returns an fs.FS for either a remote ZIP URL or a local directory path.
func FetchTemplateSource(source string) (fs.FS, error) {
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return fetchRemoteZip(source)
	}
	info, err := os.Stat(source)
	if err != nil {
		return nil, fmt.Errorf("template source %q: %w", source, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("template source %q is not a directory", source)
	}
	return os.DirFS(source), nil
}

func fetchRemoteZip(url string) (fs.FS, error) {
	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		return nil, fmt.Errorf("downloading template: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading template: HTTP %d", resp.StatusCode)
	}

	tmp, err := os.MkdirTemp("", "scaffold-tmpl-*")
	if err != nil {
		return nil, err
	}

	zipPath := filepath.Join(tmp, "templates.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		return nil, err
	}
	if _, err = io.Copy(f, resp.Body); err != nil {
		f.Close()
		return nil, err
	}
	f.Close()

	if err := unzip(zipPath, tmp); err != nil {
		return nil, fmt.Errorf("extracting template archive: %w", err)
	}
	return os.DirFS(tmp), nil
}

func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		target := filepath.Join(dest, f.Name) //nolint:gosec
		if f.FileInfo().IsDir() {
			os.MkdirAll(target, 0o755) //nolint:errcheck
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			out.Close()
			return err
		}
		_, err = io.Copy(out, rc) //nolint:gosec
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
