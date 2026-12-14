//go:build unix

package process

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func StartDetached(cwd, command string, env []string) (pid, pgid int, procStart int64, err error) {
	if strings.TrimSpace(command) == "" {
		return 0, 0, 0, fmt.Errorf("empty command")
	}
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		return 0, 0, 0, err
	}
	logDir := filepath.Join(configRuntimeLogs())
	_ = os.MkdirAll(logDir, 0o755)

	cmd := exec.Command("/bin/bash", "-lc", command)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	stdoutPath := filepath.Join(logDir, fmt.Sprintf("%d.out", time.Now().UnixNano()))
	stderrPath := filepath.Join(logDir, fmt.Sprintf("%d.err", time.Now().UnixNano()))
	outF, err := os.Create(stdoutPath)
	if err != nil {
		return 0, 0, 0, err
	}
	errF, err := os.Create(stderrPath)
	if err != nil {
		outF.Close()
		return 0, 0, 0, err
	}
	cmd.Stdout = outF
	cmd.Stderr = errF
	cmd.Stdin = nil
	if err := cmd.Start(); err != nil {
		outF.Close()
		errF.Close()
		return 0, 0, 0, err
	}
	outF.Close()
	errF.Close()
	pid = cmd.Process.Pid
	pgid, err = syscall.Getpgid(pid)
	if err != nil {
		pgid = pid
	}
	procStart = readProcStart(pid)
	_ = cmd.Process.Release()
	return pid, pgid, procStart, nil
}

func configRuntimeLogs() string {
	home := os.Getenv("PMGR_HOME")
	if home == "" {
		h, _ := os.UserHomeDir()
		home = filepath.Join(h, ".pmgr")
	}
	return filepath.Join(home, "logs")
}

func readProcStart(pid int) int64 {
	info, err := os.Stat(fmt.Sprintf("/proc/%d", pid))
	if err != nil {
		return time.Now().Unix()
	}
	return info.ModTime().Unix()
}

func Alive(pid int, procStart int64) bool {
	if pid <= 0 {
		return false
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	if err := proc.Signal(syscall.Signal(0)); err != nil {
		return false
	}
	return pidExists(pid)
}


func StopTree(pid, pgid int, timeout time.Duration) error {
	if pid <= 0 {
		return nil
	}
	target := -pid
	if pgid > 0 {
		target = -pgid
	}
	_ = syscall.Kill(target, syscall.SIGTERM)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !Alive(pid, 0) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = syscall.Kill(target, syscall.SIGKILL)
	time.Sleep(100 * time.Millisecond)
	if Alive(pid, 0) {
		return fmt.Errorf("process %d still alive after SIGKILL", pid)
	}
	return nil
}

func ChildrenPIDs(root int) []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	children := map[int][]int{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		ppid := readPPID(pid)
		if ppid > 0 {
			children[ppid] = append(children[ppid], pid)
		}
	}
	var out []int
	var walk func(int)
	walk = func(p int) {
		for _, c := range children[p] {
			out = append(out, c)
			walk(c)
		}
	}
	walk(root)
	return out
}

func readPPID(pid int) int {
	f, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "PPid:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				v, _ := strconv.Atoi(fields[1])
				return v
			}
		}
	}
	return 0
}

func PortInUse(port int) (bool, int, error) {
	if port <= 0 {
		return false, 0, nil
	}
	if path, err := exec.LookPath("ss"); err == nil {
		out, err := exec.Command(path, "-ltnp").CombinedOutput()
		if err == nil {
			needle := fmt.Sprintf(":%d ", port)
			for _, line := range strings.Split(string(out), string(byte(10))) {
				if strings.Contains(line, needle) || strings.Contains(line, fmt.Sprintf(":%d", port)) {
					if matchListenPort(line, port) {
						return true, extractPID(line), nil
					}
				}
			}
			return false, 0, nil
		}
	}
	return portInUseProc(port)
}

func matchListenPort(line string, port int) bool {
	for _, part := range strings.Fields(line) {
		if strings.HasSuffix(part, fmt.Sprintf(":%d", port)) {
			return true
		}
	}
	return false
}

func extractPID(line string) int {
	idx := strings.Index(line, "pid=")
	if idx < 0 {
		return 0
	}
	rest := line[idx+4:]
	n := 0
	for i := 0; i < len(rest); i++ {
		if rest[i] < '0' || rest[i] > '9' {
			break
		}
		n = n*10 + int(rest[i]-'0')
	}
	return n
}

func portInUseProc(port int) (bool, int, error) {
	files := []string{"/proc/net/tcp", "/proc/net/tcp6"}
	want := strings.ToUpper(fmt.Sprintf("%04X", port))
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		first := true
		for sc.Scan() {
			if first {
				first = false
				continue
			}
			fields := strings.Fields(sc.Text())
			if len(fields) < 4 {
				continue
			}
			local := fields[1]
			state := fields[3]
			if state != "0A" {
				continue
			}
			parts := strings.Split(local, ":")
			if len(parts) != 2 {
				continue
			}
			if strings.EqualFold(parts[1], want) {
				f.Close()
				return true, 0, nil
			}
		}
		f.Close()
	}
	return false, 0, nil
}
