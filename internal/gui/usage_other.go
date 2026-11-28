//go:build !linux

package gui

func MountedUsage(string) *Usage { return nil }
