package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gerbawn/pmgr/internal/config"
)

type ProjectEntry struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	AddedAt time.Time `json:"addedAt"`
	Source  string    `json:"source"` // "manual" | "pm2"
}

type Store struct {
	Projects []ProjectEntry `json:"projects"`
}

type Registry struct {
	mu   sync.Mutex
	path string
}

func New() *Registry {
	return &Registry{path: config.RegistryPath()}
}

func (r *Registry) Load() (*Store, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.loadLocked()
}

func (r *Registry) loadLocked() (*Store, error) {
	if err := config.EnsureDirs(); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Store{Projects: []ProjectEntry{}}, nil
		}
		return nil, err
	}
	var s Store
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Projects == nil {
		s.Projects = []ProjectEntry{}
	}
	return &s, nil
}

func (r *Registry) saveLocked(s *Store) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, 10)
	tmp := r.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, r.path)
}

func (r *Registry) Add(dir string) (*ProjectEntry, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", abs)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	s, err := r.loadLocked()
	if err != nil {
		return nil, err
	}
	for i := range s.Projects {
		if s.Projects[i].Path == abs {
			return &s.Projects[i], nil
		}
	}
	entry := ProjectEntry{
		ID:      slug(filepath.Base(abs)),
		Name:    filepath.Base(abs),
		Path:    abs,
		AddedAt: time.Now(),
		Source:  "manual",
	}
	ids := map[string]bool{}
	for _, p := range s.Projects {
		ids[p.ID] = true
	}
	base := entry.ID
	for i := 2; ids[entry.ID]; i++ {
		entry.ID = fmt.Sprintf("%s-%d", base, i)
	}
	s.Projects = append(s.Projects, entry)
	sort.Slice(s.Projects, func(i, j int) bool {
		return strings.ToLower(s.Projects[i].Name) < strings.ToLower(s.Projects[j].Name)
	})
	if err := r.saveLocked(s); err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *Registry) EnsurePath(path, name, source string) (*ProjectEntry, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s, err := r.loadLocked()
	if err != nil {
		return nil, err
	}
	for i := range s.Projects {
		if s.Projects[i].Path == abs {
			return &s.Projects[i], nil
		}
	}
	if name == "" {
		name = filepath.Base(abs)
	}
	entry := ProjectEntry{
		ID:      slug(name),
		Name:    name,
		Path:    abs,
		AddedAt: time.Now(),
		Source:  source,
	}
	ids := map[string]bool{}
	for _, p := range s.Projects {
		ids[p.ID] = true
	}
	base := entry.ID
	for i := 2; ids[entry.ID]; i++ {
		entry.ID = fmt.Sprintf("%s-%d", base, i)
	}
	s.Projects = append(s.Projects, entry)
	if err := r.saveLocked(s); err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *Registry) List() ([]ProjectEntry, error) {
	s, err := r.Load()
	if err != nil {
		return nil, err
	}
	return s.Projects, nil
}

func (r *Registry) Find(nameOrPath string) (*ProjectEntry, error) {
	s, err := r.Load()
	if err != nil {
		return nil, err
	}
	abs, absErr := filepath.Abs(nameOrPath)
	for i := range s.Projects {
		p := &s.Projects[i]
		if p.ID == nameOrPath || p.Name == nameOrPath {
			return p, nil
		}
		if absErr == nil && p.Path == abs {
			return p, nil
		}
	}
	return nil, fmt.Errorf("project not found: %s", nameOrPath)
}

func slug(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '.' || r == '/':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "project"
	}
	return strings.ToLower(out)
}
