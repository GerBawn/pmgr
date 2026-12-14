package watch

import (
	"fmt"
	"time"

	"github.com/gerbawn/pmgr/internal/manager"
	"github.com/gerbawn/pmgr/internal/process"
)

const (
	maxRestarts = 5
	baseBackoff = 2 * time.Second
)

func Loop(m *manager.Manager, interval time.Duration, logfn func(string)) {
	if logfn == nil {
		logfn = func(string) {}
	}
	if interval <= 0 {
		interval = 2 * time.Second
	}
	for {
		tick(m, logfn)
		time.Sleep(interval)
	}
}

func tick(m *manager.Manager, logfn func(string)) {
	recs, err := process.ListRecords()
	if err != nil {
		return
	}
	for _, rec := range recs {
		if rec.ManagedBy != "pmgr" {
			continue
		}
		if rec.Intentional {
			continue
		}
		if rec.PID <= 0 {
			continue
		}
		if process.Alive(rec.PID, rec.ProcStart) {
			continue
		}
		rec.LastExitAt = time.Now()
		rec.LastError = "process exited unexpectedly"
		if rec.Restarts >= maxRestarts {
			logfn(fmt.Sprintf("give up restart %s/%s after %d tries", rec.ProjectID, rec.Service, rec.Restarts))
			_ = process.SaveRecord(rec)
			continue
		}
		shift := rec.Restarts
		if shift > 4 {
			shift = 4
		}
		backoff := baseBackoff * time.Duration(1<<uint(shift))
		logfn(fmt.Sprintf("crash detected %s/%s; restart in %s (try %d)", rec.ProjectID, rec.Service, backoff, rec.Restarts+1))
		_ = process.SaveRecord(rec)
		time.Sleep(backoff)
		fresh, _ := process.LoadRecord(rec.ProjectID, rec.Service)
		if fresh != nil && fresh.Intentional {
			continue
		}
		if err := m.Start(rec.ProjectID, rec.Service); err != nil {
			rec.LastError = err.Error()
			rec.Restarts++
			_ = process.SaveRecord(rec)
			logfn(fmt.Sprintf("restart failed %s/%s: %v", rec.ProjectID, rec.Service, err))
			continue
		}
		newRec, _ := process.LoadRecord(rec.ProjectID, rec.Service)
		if newRec != nil {
			newRec.Restarts = rec.Restarts + 1
			_ = process.SaveRecord(newRec)
		}
		logfn(fmt.Sprintf("restarted %s/%s", rec.ProjectID, rec.Service))
	}
}

func Once(m *manager.Manager) {
	tick(m, func(string) {})
}
