package gui

import "syscall"

// MountedUsage reads filesystem counters without opening files or modifying the volume.
func MountedUsage(target string) *Usage {
	var stat syscall.Statfs_t
	if syscall.Statfs(target, &stat) != nil || stat.Bsize <= 0 || stat.Blocks == 0 || stat.Bfree > stat.Blocks {
		return nil
	}
	unit := uint64(stat.Frsize)
	if stat.Frsize <= 0 {
		unit = uint64(stat.Bsize)
	}
	return &Usage{Used: (stat.Blocks - stat.Bfree) * unit, Free: stat.Bfree * unit}
}
