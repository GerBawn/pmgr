package process

import "syscall"

// pidExists uses signal 0 only, so it works on Linux and macOS alike.
// EPERM means the process exists but belongs to another user.
func pidExists(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

// InGroup reports whether pid belongs to process group pgid.
func InGroup(pid, pgid int) bool {
	if pid <= 0 || pgid <= 0 {
		return false
	}
	g, err := syscall.Getpgid(pid)
	if err != nil {
		return false
	}
	return g == pgid
}
