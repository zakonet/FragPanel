//go:build !linux

package syscheck

// FreeBytes is unavailable on platforms without the Linux Statfs implementation.
func FreeBytes(string) (uint64, bool) {
	return 0, false
}
