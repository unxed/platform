//go:build linux || openbsd || dragonfly || solaris || illumos
package platform

import "syscall"
import "time"

func getAtim(stat *syscall.Stat_t) time.Time {
	return time.Unix(int64(stat.Atim.Sec), int64(stat.Atim.Nsec))
}
func getCtim(stat *syscall.Stat_t) time.Time {
	return time.Unix(int64(stat.Ctim.Sec), int64(stat.Ctim.Nsec))
}