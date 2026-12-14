package process

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// PortListeners returns whether port is listening and the listening pids (may be empty
// if the OS does not reveal them).
func PortListeners(port int) (bool, []int, error) {
	if port <= 0 {
		return false, nil, nil
	}
	if path, err := exec.LookPath("ss"); err == nil {
		if out, err := exec.Command(path, "-ltnpH").CombinedOutput(); err == nil {
			inUse := false
			var pids []int
			for _, line := range strings.Split(string(out), string(byte(10))) {
				if matchListenPort(line, port) {
					inUse = true
					pids = append(pids, extractPIDs(line)...)
				}
			}
			return inUse, pids, nil
		}
	}
	// macOS / fallback: lsof
	if path, err := exec.LookPath("lsof"); err == nil {
		out, _ := exec.Command(path, "-nP", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-Fpn").CombinedOutput()
		var pids []int
		inUse := false
		for _, line := range strings.Split(string(out), string(byte(10))) {
			if strings.HasPrefix(line, "p") {
				inUse = true
				if v, err := strconv.Atoi(strings.TrimSpace(line[1:])); err == nil {
					pids = append(pids, v)
				}
			} else if strings.HasPrefix(line, "n") {
				inUse = true
			}
		}
		return inUse, pids, nil
	}
	inUse, err := portListeningProc(port)
	return inUse, nil, err
}

func extractPIDs(line string) []int {
	var out []int
	rest := line
	for {
		idx := strings.Index(rest, "pid=")
		if idx < 0 {
			return out
		}
		rest = rest[idx+4:]
		n := 0
		i := 0
		for ; i < len(rest) && rest[i] >= '0' && rest[i] <= '9'; i++ {
			n = n*10 + int(rest[i]-'0')
		}
		if i > 0 {
			out = append(out, n)
		}
	}
}

func portListeningProc(port int) (bool, error) {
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
			if len(fields) < 4 || fields[3] != "0A" {
				continue
			}
			parts := strings.Split(fields[1], ":")
			if len(parts) == 2 && strings.EqualFold(parts[1], want) {
				f.Close()
				return true, nil
			}
		}
		f.Close()
	}
	return false, nil
}
