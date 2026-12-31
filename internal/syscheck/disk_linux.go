//go:build linux

package syscheck

import "syscall"

// FreeBytes reports the currently available bytes on the filesystem holding path.
func FreeBytes(path string) (uint64, bool) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0, false
	}
	return stat.Bavail * uint64(stat.Bsize), true
}
