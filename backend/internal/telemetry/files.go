package telemetry

import (
	"os"
	"path/filepath"
)

func ensureDir(dir string) error { return os.MkdirAll(dir, 0o750) }

func createFile(name string) (*os.File, error) { return os.Create(filepath.Clean(name)) }
