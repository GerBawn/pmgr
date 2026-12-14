package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const ProjectFileName = "project-manager.json"

// ServiceConfig is one service under project-manager.json.
type ServiceConfig struct {
	Dev       string `json:"dev,omitempty"`
	Start     string `json:"start,omitempty"`
	Stop      string `json:"stop,omitempty"`
	Reload    string `json:"reload,omitempty"`
	Port      int    `json:"port,omitempty"`
	Autostart bool   `json:"autostart,omitempty"`
}

// ProjectFile is the on-disk project-manager.json.
type ProjectFile struct {
	Services map[string]ServiceConfig `json:"services"`
}

func ProjectFilePath(dir string) string {
	return filepath.Join(dir, ProjectFileName)
}

func LoadProjectFile(dir string) (*ProjectFile, error) {
	data, err := os.ReadFile(ProjectFilePath(dir))
	if err != nil {
		return nil, err
	}
	var pf ProjectFile
	if err := json.Unmarshal(data, &pf); err != nil {
		return nil, fmt.Errorf("parse %s: %w", ProjectFileName, err)
	}
	if pf.Services == nil {
		pf.Services = map[string]ServiceConfig{}
	}
	return &pf, nil
}

func SaveProjectFile(dir string, pf *ProjectFile) error {
	data, err := json.MarshalIndent(pf, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, 10)
	return os.WriteFile(ProjectFilePath(dir), data, 0o644)
}

func (s ServiceConfig) Command(preferDev bool) string {
	if preferDev && strings.TrimSpace(s.Dev) != "" {
		return s.Dev
	}
	if strings.TrimSpace(s.Start) != "" {
		return s.Start
	}
	return strings.TrimSpace(s.Dev)
}

func (s ServiceConfig) HasCommand() bool {
	return strings.TrimSpace(s.Dev) != "" || strings.TrimSpace(s.Start) != ""
}
