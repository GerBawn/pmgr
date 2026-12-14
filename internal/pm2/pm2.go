package pm2

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Process struct {
	Name   string
	Cwd    string
	Status string
	PID    int
	PM2ID  int
	Port   int
	Script string
}

type EcosystemApp struct {
	Name   string
	Script string
	Cwd    string
	Args   []string
	Env    map[string]string
	Port   int
}

var ecosystemNames = []string{
	"ecosystem.config.js",
	"ecosystem.config.cjs",
	"ecosystem.config.mjs",
	"ecosystem.config.json",
	"pm2.config.js",
	"pm2.config.cjs",
	"pm2.config.json",
}

func FindEcosystem(dir string) string {
	for _, name := range ecosystemNames {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func LoadEcosystem(dir string) ([]EcosystemApp, error) {
	path := FindEcosystem(dir)
	if path == "" {
		return nil, nil
	}
	if strings.EqualFold(filepath.Ext(path), ".json") {
		return loadEcosystemJSON(path, dir)
	}
	return loadEcosystemJS(path, dir)
}

func loadEcosystemJSON(path, dir string) ([]EcosystemApp, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	return parseApps(raw, dir)
}

func loadEcosystemJS(path, dir string) ([]EcosystemApp, error) {
	node, err := exec.LookPath("node")
	if err != nil {
		return nil, fmt.Errorf("node required to read %s", filepath.Base(path))
	}
	var cmd *exec.Cmd
	if strings.HasSuffix(path, ".mjs") {
		cmd = exec.Command(node, "--input-type=module", "-e",
			"import { pathToFileURL } from 'url'; const m = await import(pathToFileURL(process.argv[1]).href); console.log(JSON.stringify(m.default||m));",
			path)
	} else {
		cmd = exec.Command(node, "-e",
			"const mod = require(process.argv[1]); console.log(JSON.stringify(mod));",
			path)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("eval ecosystem: %w: %s", err, string(out))
	}
	var raw map[string]any
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, err
	}
	return parseApps(raw, dir)
}

func parseApps(raw map[string]any, defaultCwd string) ([]EcosystemApp, error) {
	appsRaw, ok := raw["apps"]
	if !ok {
		appsRaw = []any{raw}
	}
	list, ok := appsRaw.([]any)
	if !ok {
		return nil, fmt.Errorf("ecosystem apps must be array")
	}
	var out []EcosystemApp
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		app := EcosystemApp{Cwd: defaultCwd, Env: map[string]string{}}
		if v, ok := m["name"].(string); ok {
			app.Name = v
		}
		if v, ok := m["script"].(string); ok {
			app.Script = v
		}
		if v, ok := m["cwd"].(string); ok && v != "" {
			if filepath.IsAbs(v) {
				app.Cwd = v
			} else {
				app.Cwd = filepath.Join(defaultCwd, v)
			}
		}
		if env, ok := m["env"].(map[string]any); ok {
			for k, val := range env {
				app.Env[k] = fmt.Sprint(val)
				if strings.EqualFold(k, "PORT") {
					fmt.Sscanf(fmt.Sprint(val), "%d", &app.Port)
				}
			}
		}
		if app.Name == "" {
			app.Name = filepath.Base(app.Script)
		}
		if app.Script == "" {
			continue
		}
		out = append(out, app)
	}
	return out, nil
}

func ListRunning() ([]Process, error) {
	pm2Path, err := exec.LookPath("pm2")
	if err != nil {
		return nil, nil
	}
	out, err := exec.Command(pm2Path, "jlist").CombinedOutput()
	if err != nil {
		return nil, nil
	}
	trim := strings.TrimSpace(string(out))
	if trim == "" || trim == "[]" {
		return []Process{}, nil
	}
	var raw []map[string]any
	if err := json.Unmarshal([]byte(trim), &raw); err != nil {
		return nil, fmt.Errorf("pm2 jlist parse: %w", err)
	}
	var outList []Process
	for _, item := range raw {
		p := Process{}
		if v, ok := item["name"].(string); ok {
			p.Name = v
		}
		if v, ok := item["pm_id"].(float64); ok {
			p.PM2ID = int(v)
		}
		if v, ok := item["pid"].(float64); ok {
			p.PID = int(v)
		}
		if env, ok := item["pm2_env"].(map[string]any); ok {
			if v, ok := env["status"].(string); ok {
				p.Status = v
			}
			if v, ok := env["pm_cwd"].(string); ok {
				p.Cwd = v
			}
			if v, ok := env["pm_exec_path"].(string); ok {
				p.Script = v
			}
		}
		outList = append(outList, p)
	}
	return outList, nil
}

func GroupByCwd(procs []Process) map[string][]Process {
	m := map[string][]Process{}
	for _, p := range procs {
		cwd := p.Cwd
		if cwd == "" {
			cwd = "(unknown)"
		}
		m[cwd] = append(m[cwd], p)
	}
	return m
}
