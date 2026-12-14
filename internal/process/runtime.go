package process

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gerbawn/pmgr/internal/config"
)

// Record tracks a managed process for one service.
type Record struct {
	ProjectID   string    `json:"projectId"`
	Service     string    `json:"service"`
	PID         int       `json:"pid"`
	PGID        int       `json:"pgid"`
	Command     string    `json:"command"`
	Cwd         string    `json:"cwd"`
	StartedAt   time.Time `json:"startedAt"`
	ProcStart   int64     `json:"procStart"` // unix seconds from /proc or best-effort
	Intentional bool      `json:"intentionalStop"`
	Restarts    int       `json:"restarts"`
	LastExitAt  time.Time `json:"lastExitAt,omitempty"`
	LastError   string    `json:"lastError,omitempty"`
	ManagedBy   string    `json:"managedBy"` // "pmgr" | "pm2"
}

func recordPath(projectID, service string) string {
	safe := projectID + "__" + service + ".json"
	return filepath.Join(config.RuntimeDir(), safe)
}

func SaveRecord(rec *Record) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, 10)
	path := recordPath(rec.ProjectID, rec.Service)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func LoadRecord(projectID, service string) (*Record, error) {
	data, err := os.ReadFile(recordPath(projectID, service))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var rec Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func DeleteRecord(projectID, service string) error {
	err := os.Remove(recordPath(projectID, service))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func ListRecords() ([]*Record, error) {
	if err := config.EnsureDirs(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(config.RuntimeDir())
	if err != nil {
		return nil, err
	}
	var out []*Record
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(config.RuntimeDir(), e.Name()))
		if err != nil {
			continue
		}
		var rec Record
		if err := json.Unmarshal(data, &rec); err != nil {
			continue
		}
		out = append(out, &rec)
	}
	return out, nil
}

func Key(projectID, service string) string {
	return fmt.Sprintf("%s/%s", projectID, service)
}
