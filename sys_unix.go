//go:build !windows
package platform

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func IsHidden(path string, name string, info os.FileInfo) bool {
	return strings.HasPrefix(name, ".")
}

func EnablePrivilege(name string) {}

func Lchmod(name string, mode os.FileMode) error {
	var flags int
	flags = unix.AT_SYMLINK_NOFOLLOW
	err := unix.Fchmodat(unix.AT_FDCWD, name, uint32(mode), flags)
	if err != nil {
		return &os.PathError{Op: "lchmod", Path: name, Err: err}
	}
	return nil
}

func Lchtimes(name string, mode os.FileMode, atime, mtime time.Time) error {
	at := unix.NsecToTimeval(atime.UnixNano())
	mt := unix.NsecToTimeval(mtime.UnixNano())
	tv := [2]unix.Timeval{at, mt}
	err := unix.Lutimes(name, tv[:])
	if err != nil {
		return &os.PathError{Op: "lchtimes", Path: name, Err: err}
	}
	return nil
}

func Lchown(name string, uid, gid int) error {
	return os.Lchown(name, uid, gid)
}

func RedirectStderr(f *os.File) error {
	return unix.Dup2(int(f.Fd()), 2)
}

func CountOpenFDs() int {
	files, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return -1
	}
	return len(files)
}

func WatchResizeSignal(c chan os.Signal) {}

func InitTerminalOS() {}

func GetPlatformTimes(info os.FileInfo) (atime, ctime time.Time, uid, gid int, winAttrs uint32, devMajor, devMinor int64) {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		atime = getAtim(stat)
		ctime = getCtim(stat)
		uid = int(stat.Uid)
		gid = int(stat.Gid)
		devMajor = int64(unix.Major(uint64(stat.Rdev)))
		devMinor = int64(unix.Minor(uint64(stat.Rdev)))
	}
	return
}

func GetHardLinkKey(fi os.FileInfo) (string, bool) {
	sys, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || sys.Nlink <= 1 {
		return "", false
	}
	return fmt.Sprintf("%d:%d", sys.Dev, sys.Ino), true
}

func Mknod(name string, mode uint32, major, minor int64) error {
	dev := unix.Mkdev(uint32(major), uint32(minor))
	return unix.Mknod(name, mode, int(dev))
}

func Llistxattr(path string, dest []byte) (sz int, err error) {
	return unix.Llistxattr(path, dest)
}

func Lgetxattr(path string, attr string, dest []byte) (sz int, err error) {
	return unix.Lgetxattr(path, attr, dest)
}

func Lsetxattr(path string, attr string, data []byte, flags int) error {
	return unix.Lsetxattr(path, attr, data, flags)
}

func ApplyNtfsAcl(path string, acl []byte) error {
	return nil
}

func ApplyPlatformAttributes(path string, winAttrs uint32) error {
	return nil
}

func LookupUser(name string) (int, error) {
	u, err := user.Lookup(name)
	if err != nil {
		return -1, err
	}
	return strconv.Atoi(u.Uid)
}

func LookupGroup(name string) (int, error) {
	g, err := user.LookupGroup(name)
	if err != nil {
		return -1, err
	}
	return strconv.Atoi(g.Gid)
}