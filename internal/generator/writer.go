package generator

import (
	"os"
	"path/filepath"
)

// RealWriter creates directories and writes files under Root.
type RealWriter struct {
	Root      string
	collected []string
}

func (w *RealWriter) MkdirAll(path string) error {
	return os.MkdirAll(filepath.Join(w.Root, path), 0o755)
}

func (w *RealWriter) Write(path string, content []byte) error {
	full := filepath.Join(w.Root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(full, content, 0o644); err != nil {
		return err
	}
	w.collected = append(w.collected, path)
	return nil
}

func (w *RealWriter) Files() []string { return w.collected }

// DryRunWriter records what would be written without touching the filesystem.
type DryRunWriter struct {
	collected []string
}

func (w *DryRunWriter) MkdirAll(_ string) error { return nil }

func (w *DryRunWriter) Write(path string, _ []byte) error {
	w.collected = append(w.collected, path)
	return nil
}

func (w *DryRunWriter) Files() []string { return w.collected }
