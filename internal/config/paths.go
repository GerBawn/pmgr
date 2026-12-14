package config

import (
	"os"
	"path/filepath"
)

func HomeDir() string {
	if h := os.Getenv("PMGR_HOME"); h != "" {
		return h
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, ".pmgr")
}

func RegistryPath() string {
	return filepath.Join(HomeDir(), "projects.json")
}

func RuntimeDir() string {
	return filepath.Join(HomeDir(), "runtime")
}

func EnsureDirs() error {
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return err
	}
	return os.MkdirAll(RuntimeDir(), 0o755)
}
