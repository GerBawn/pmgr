package status

import (
	"fmt"

	"github.com/gerbawn/pmgr/internal/process"
)

type Kind string

const (
	Running      Kind = "running"
	Stopped      Kind = "stopped"
	Crashed      Kind = "crashed"
	PortOccupied Kind = "port_occupied"
	// PortNotListening: 进程还在，但配置的端口没有在听（启动中或没有真正提供服务）。
	PortNotListening Kind = "port_not_listening"
	Unknown          Kind = "unknown"
)

func (k Kind) ZH() string {
	switch k {
	case Running:
		return "运行中"
	case Stopped:
		return "已停止"
	case Crashed:
		return "异常"
	case PortOccupied:
		return "端口被占用"
	case PortNotListening:
		return "端口未监听"
	default:
		return "未知"
	}
}

type Snapshot struct {
	Kind      Kind   `json:"kind"`
	PID       int    `json:"pid"`
	Port      int    `json:"port"`
	PortPID   int    `json:"portPID"`
	ManagedBy string `json:"managedBy"`
	Message   string `json:"message"`
	Autostart bool   `json:"autostart"`
}

// Resolve decides status from managed record + port.
//
// 配置了 port 时：进程在且该端口由本服务的进程组在听，才是运行中；
// 进程在但端口没在听：端口未监听；端口被别的进程在听：端口被占用。
func Resolve(rec *process.Record, port int) Snapshot {
	snap := Snapshot{Port: port, Kind: Stopped}

	inUse := false
	var listeners []int
	if port > 0 {
		inUse, listeners, _ = process.PortListeners(port)
		if len(listeners) > 0 {
			snap.PortPID = listeners[0]
		}
	}

	alive := false
	if rec != nil {
		snap.ManagedBy = rec.ManagedBy
		snap.PID = rec.PID
		alive = process.Alive(rec.PID, rec.ProcStart)
	}

	if alive {
		if port <= 0 {
			snap.Kind = Running
			return snap
		}
		if !inUse {
			snap.Kind = PortNotListening
			snap.Message = fmt.Sprintf("process %d alive but port %d is not listening", rec.PID, port)
			return snap
		}
		if len(listeners) > 0 && rec.PGID > 0 {
			ours := false
			for _, lp := range listeners {
				if lp == rec.PID || process.InGroup(lp, rec.PGID) {
					ours = true
					break
				}
			}
			if !ours {
				snap.Kind = PortOccupied
				snap.Message = fmt.Sprintf("port %d held by pid %d, not by this service", port, listeners[0])
				return snap
			}
		}
		snap.Kind = Running
		return snap
	}

	if rec != nil {
		if rec.Intentional {
			snap.Kind = Stopped
		} else if !rec.LastExitAt.IsZero() || rec.LastError != "" || rec.PID > 0 {
			snap.Kind = Crashed
			snap.Message = rec.LastError
		}
	}
	if port > 0 && inUse {
		snap.Kind = PortOccupied
		if len(listeners) > 0 {
			snap.Message = fmt.Sprintf("port %d held by pid %d", port, listeners[0])
		} else {
			snap.Message = fmt.Sprintf("port %d is held by another process", port)
		}
	}
	return snap
}
