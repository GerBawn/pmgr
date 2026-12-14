package manager

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gerbawn/pmgr/internal/config"
	"github.com/gerbawn/pmgr/internal/pm2"
	"github.com/gerbawn/pmgr/internal/process"
	"github.com/gerbawn/pmgr/internal/registry"
	"github.com/gerbawn/pmgr/internal/status"
)

type ServiceView struct {
	ProjectID   string          `json:"projectId"`
	ProjectName string          `json:"projectName"`
	ProjectPath string          `json:"projectPath"`
	Service     string          `json:"service"`
	Source      string          `json:"source"`
	Command     string          `json:"command"`
	StopCmd     string          `json:"stopCmd"`
	ReloadCmd   string          `json:"reloadCmd"`
	Port        int             `json:"port"`
	Autostart   bool            `json:"autostart"`
	Status      status.Snapshot `json:"status"`
	Single      bool            `json:"single"`
}


type ProjectView struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Path     string        `json:"path"`
	Source   string        `json:"source"`
	Services []ServiceView `json:"services"`
}


type Manager struct {
	Reg *registry.Registry
}

func New() *Manager {
	return &Manager{Reg: registry.New()}
}

func (m *Manager) Add(dir string) (*registry.ProjectEntry, error) {
	entry, err := m.Reg.Add(dir)
	if err != nil {
		return nil, err
	}
	// If no project-manager.json and no ecosystem, create a minimal stub? No — user provides config.
	return entry, nil
}

func (m *Manager) Discover() ([]ProjectView, error) {
	manual, err := m.Reg.List()
	if err != nil {
		return nil, err
	}
	byPath := map[string]*ProjectView{}
	order := []string{}

	addProj := func(id, name, path, source string) *ProjectView {
		abs, _ := filepath.Abs(path)
		if abs == "" {
			abs = path
		}
		if p, ok := byPath[abs]; ok {
			return p
		}
		p := &ProjectView{ID: id, Name: name, Path: abs, Source: source}
		byPath[abs] = p
		order = append(order, abs)
		return p
	}

	for _, e := range manual {
		addProj(e.ID, e.Name, e.Path, e.Source)
	}

	// Merge PM2 running processes (auto list)
	pm2procs, _ := pm2.ListRunning()
	for cwd, procs := range pm2.GroupByCwd(pm2procs) {
		if cwd == "(unknown)" {
			continue
		}
		name := filepath.Base(cwd)
		entry, err := m.Reg.EnsurePath(cwd, name, "pm2")
		if err != nil {
			continue
		}
		pv := addProj(entry.ID, entry.Name, entry.Path, "pm2")
		for _, proc := range procs {
			sv := ServiceView{
				ProjectID:   pv.ID,
				ProjectName: pv.Name,
				ProjectPath: pv.Path,
				Service:     proc.Name,
				Source:      "pm2",
				Port:        proc.Port,
			}
			st := status.Stopped
			if proc.Status == "online" {
				st = status.Running
			} else if proc.Status == "errored" || proc.Status == "stopping" {
				st = status.Crashed
			}
			sv.Status = status.Snapshot{Kind: st, PID: proc.PID, ManagedBy: "pm2"}
			// Avoid duplicate if later filled from config with same name
			exists := false
			for _, existing := range pv.Services {
				if existing.Service == sv.Service {
					exists = true
					break
				}
			}
			if !exists {
				pv.Services = append(pv.Services, sv)
			}
		}
	}

	// Fill services from project-manager.json / ecosystem for each project
	for _, abs := range order {
		pv := byPath[abs]
		m.fillServices(pv)
	}

	var out []ProjectView
	for _, abs := range order {
		pv := byPath[abs]
		single := len(pv.Services) == 1
		for i := range pv.Services {
			pv.Services[i].Single = single
			pv.Services[i].ProjectID = pv.ID
			pv.Services[i].ProjectName = pv.Name
			pv.Services[i].ProjectPath = pv.Path
		}
		out = append(out, *pv)
	}
	return out, nil
}

func (m *Manager) fillServices(pv *ProjectView) {
	existing := map[string]int{}
	for i, s := range pv.Services {
		existing[s.Service] = i
	}

	if pf, err := config.LoadProjectFile(pv.Path); err == nil && pf != nil {
		for name, cfg := range pf.Services {
			sv := ServiceView{
				ProjectID:   pv.ID,
				ProjectName: pv.Name,
				ProjectPath: pv.Path,
				Service:     name,
				Source:      "project-manager",
				Command:     cfg.Command(true),
				StopCmd:     cfg.Stop,
				ReloadCmd:   cfg.Reload,
				Port:        cfg.Port,
				Autostart:   cfg.Autostart,
			}
			rec, _ := process.LoadRecord(pv.ID, name)
			if rec == nil {
				// try legacy key by name only path hash — also try service name with project path base
			}
			sv.Status = status.Resolve(rec, cfg.Port)
			if idx, ok := existing[name]; ok {
				// Prefer our config metadata, keep pm2 running pid if ours not alive
				if sv.Status.Kind != status.Running && pv.Services[idx].Status.Kind == status.Running {
					sv.Status = pv.Services[idx].Status
					sv.Source = "pm2+project-manager"
				}
				pv.Services[idx] = sv
			} else {
				pv.Services = append(pv.Services, sv)
				existing[name] = len(pv.Services) - 1
			}
		}
		return
	}

	apps, err := pm2.LoadEcosystem(pv.Path)
	if err == nil && len(apps) > 0 {
		for _, app := range apps {
			sv := ServiceView{
				ProjectID:   pv.ID,
				ProjectName: pv.Name,
				ProjectPath: pv.Path,
				Service:     app.Name,
				Source:      "ecosystem",
				Command:     ecosystemCommand(app),
				Port:        app.Port,
			}
			rec, _ := process.LoadRecord(pv.ID, app.Name)
			sv.Status = status.Resolve(rec, app.Port)
			if idx, ok := existing[app.Name]; ok {
				if sv.Status.Kind != status.Running && pv.Services[idx].Status.Kind == status.Running {
					sv.Status = pv.Services[idx].Status
				}
				// merge command from ecosystem
				if pv.Services[idx].Command == "" {
					pv.Services[idx].Command = sv.Command
				}
				pv.Services[idx].Source = "ecosystem"
			} else {
				pv.Services = append(pv.Services, sv)
				existing[app.Name] = len(pv.Services) - 1
			}
		}
	}
}

func ParseTarget(target string) (project, service string) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", ""
	}
	if i := strings.IndexByte(target, '/'); i >= 0 {
		return target[:i], target[i+1:]
	}
	return target, ""
}

func (m *Manager) FindService(project, service string) (*ServiceView, error) {
	views, err := m.Discover()
	if err != nil {
		return nil, err
	}
	for _, pv := range views {
		if pv.ID != project && pv.Name != project && pv.Path != project {
			// also allow basename
			if filepath.Base(pv.Path) != project {
				continue
			}
		}
		if service == "" {
			if len(pv.Services) == 1 {
				s := pv.Services[0]
				return &s, nil
			}
			return nil, fmt.Errorf("project %s has %d services; specify project/service", pv.Name, len(pv.Services))
		}
		for _, s := range pv.Services {
			if s.Service == service {
				s := s
				return &s, nil
			}
		}
		return nil, fmt.Errorf("service not found: %s/%s", pv.Name, service)
	}
	return nil, fmt.Errorf("project not found: %s", project)
}

func (m *Manager) Start(project, service string) error {
	if service == "" {
		views, err := m.Discover()
		if err != nil {
			return err
		}
		var pv *ProjectView
		for i := range views {
			if views[i].ID == project || views[i].Name == project || filepath.Base(views[i].Path) == project {
				pv = &views[i]
				break
			}
		}
		if pv == nil {
			return fmt.Errorf("project not found: %s", project)
		}
		var errs []string
		for _, s := range pv.Services {
			if err := m.startOne(&s); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", s.Service, err))
			}
		}
		if len(errs) > 0 {
			return fmt.Errorf(strings.Join(errs, "; "))
		}
		return nil
	}
	sv, err := m.FindService(project, service)
	if err != nil {
		return err
	}
	return m.startOne(sv)
}

func (m *Manager) startOne(sv *ServiceView) error {
	if sv.Status.Kind == status.Running && sv.Status.ManagedBy == "pmgr" {
		return nil
	}
	// 进程还在（例如端口未监听）时不再重复拉起一份
	if rec, _ := process.LoadRecord(sv.ProjectID, sv.Service); rec != nil && process.Alive(rec.PID, rec.ProcStart) {
		return nil
	}
	cmd := sv.Command
	if cmd == "" {
		// reload from file
		if pf, err := config.LoadProjectFile(sv.ProjectPath); err == nil {
			if cfg, ok := pf.Services[sv.Service]; ok {
				cmd = cfg.Command(true)
				sv.Port = cfg.Port
				sv.StopCmd = cfg.Stop
			}
		}
	}
	if strings.TrimSpace(cmd) == "" {
		if sv.Source == "pm2" || sv.Source == "ecosystem" {
			return fmt.Errorf("%s/%s is managed by PM2/ecosystem; start via pm2 or add project-manager.json commands", sv.ProjectName, sv.Service)
		}
		return fmt.Errorf("no start command for %s/%s", sv.ProjectName, sv.Service)
	}
	pid, pgid, procStart, err := process.StartDetached(sv.ProjectPath, cmd, nil)
	if err != nil {
		return err
	}
	rec := &process.Record{
		ProjectID:   sv.ProjectID,
		Service:     sv.Service,
		PID:         pid,
		PGID:        pgid,
		Command:     cmd,
		Cwd:         sv.ProjectPath,
		StartedAt:   time.Now(),
		ProcStart:   procStart,
		Intentional: false,
		ManagedBy:   "pmgr",
	}
	return process.SaveRecord(rec)
}

func (m *Manager) Stop(project, service string) error {
	if service == "" {
		views, err := m.Discover()
		if err != nil {
			return err
		}
		var pv *ProjectView
		for i := range views {
			if views[i].ID == project || views[i].Name == project || filepath.Base(views[i].Path) == project {
				pv = &views[i]
				break
			}
		}
		if pv == nil {
			return fmt.Errorf("project not found: %s", project)
		}
		var errs []string
		for _, s := range pv.Services {
			if err := m.stopOne(&s); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", s.Service, err))
			}
		}
		if len(errs) > 0 {
			return fmt.Errorf(strings.Join(errs, "; "))
		}
		return nil
	}
	sv, err := m.FindService(project, service)
	if err != nil {
		return err
	}
	return m.stopOne(sv)
}

func (m *Manager) stopOne(sv *ServiceView) error {
	rec, err := process.LoadRecord(sv.ProjectID, sv.Service)
	if err != nil {
		return err
	}
	if rec == nil {
		if sv.Status.ManagedBy == "pm2" && sv.Status.Kind == status.Running {
			return fmt.Errorf("%s/%s is running under PM2; stop it with pm2 (pmgr will not kill foreign PM2 processes automatically in v1 when no record exists)", sv.ProjectName, sv.Service)
		}
		return nil
	}
	rec.Intentional = true
	_ = process.SaveRecord(rec)

	if strings.TrimSpace(sv.StopCmd) != "" {
		_, _, _, err := process.StartDetached(sv.ProjectPath, sv.StopCmd, nil)
		if err != nil {
			return err
		}
		// wait a bit then ensure tree stopped
		time.Sleep(500 * time.Millisecond)
	}
	if process.Alive(rec.PID, rec.ProcStart) {
		if err := process.StopTree(rec.PID, rec.PGID, 3*time.Second); err != nil {
			return err
		}
	}
	rec.PID = 0
	rec.PGID = 0
	rec.Intentional = true
	rec.LastExitAt = time.Now()
	return process.SaveRecord(rec)
}

func (m *Manager) Restart(project, service string) error {
	if err := m.Stop(project, service); err != nil {
		return err
	}
	time.Sleep(200 * time.Millisecond)
	return m.Start(project, service)
}

func (m *Manager) SetAutostart(project, service string, on bool) error {
	sv, err := m.FindService(project, service)
	if err != nil {
		return err
	}
	pf, err := config.LoadProjectFile(sv.ProjectPath)
	if err != nil {
		if os.IsNotExist(err) {
			pf = &config.ProjectFile{Services: map[string]config.ServiceConfig{}}
		} else {
			return err
		}
	}
	cfg := pf.Services[sv.Service]
	if !cfg.HasCommand() && sv.Command != "" {
		cfg.Dev = sv.Command
	}
	cfg.Autostart = on
	if cfg.Port == 0 {
		cfg.Port = sv.Port
	}
	pf.Services[sv.Service] = cfg
	return config.SaveProjectFile(sv.ProjectPath, pf)
}

func (m *Manager) AutostartAll() []string {
	views, err := m.Discover()
	if err != nil {
		return []string{err.Error()}
	}
	var logs []string
	for _, pv := range views {
		for _, s := range pv.Services {
			if !s.Autostart {
				continue
			}
			if s.Status.Kind == status.Running {
				logs = append(logs, fmt.Sprintf("skip %s/%s (already running)", pv.Name, s.Service))
				continue
			}
			if err := m.startOne(&s); err != nil {
				logs = append(logs, fmt.Sprintf("autostart fail %s/%s: %v", pv.Name, s.Service, err))
			} else {
				logs = append(logs, fmt.Sprintf("autostart %s/%s", pv.Name, s.Service))
			}
		}
	}
	return logs
}

func ecosystemCommand(app pm2.EcosystemApp) string {
	script := app.Script
	if script == "" {
		return ""
	}
	lower := strings.ToLower(script)
	switch {
	case strings.HasSuffix(lower, ".js"), strings.HasSuffix(lower, ".cjs"), strings.HasSuffix(lower, ".mjs"):
		return "node " + quoteArg(script)
	case strings.HasSuffix(lower, ".py"):
		return "python3 " + quoteArg(script)
	default:
		return script
	}
}

func quoteArg(s string) string {
	return strconv.Quote(s)
}

// FindProject returns the project view matching name, id or path.
func (m *Manager) FindProject(project string) (*ProjectView, error) {
	views, err := m.Discover()
	if err != nil {
		return nil, err
	}
	for i := range views {
		pv := views[i]
		if pv.ID == project || pv.Name == project || pv.Path == project || filepath.Base(pv.Path) == project {
			return &pv, nil
		}
	}
	return nil, fmt.Errorf("project not found: %s", project)
}
