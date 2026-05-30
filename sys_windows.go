//go:build windows
package platform

import (
	"errors"
	"os"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

func IsHidden(path string, name string, info os.FileInfo) bool {
	if info != nil {
		if stat, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
			if stat.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0 {
				return true
			}
		}
	}
	return strings.HasPrefix(name, ".")
}

func EnablePrivilege(name string) {
	var token windows.Token
	err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token)
	if err != nil {
		return
	}
	defer token.Close()

	var luid windows.LUID
	err = windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr(name), &luid)
	if err != nil {
		return
	}

	privs := windows.Tokenprivileges{
		PrivilegeCount: 1,
		Privileges: [1]windows.LUIDAndAttributes{
			{Luid: luid, Attributes: windows.SE_PRIVILEGE_ENABLED},
		},
	}

	_ = windows.AdjustTokenPrivileges(token, false, &privs, 0, nil, nil)
}

func Lchmod(name string, mode os.FileMode) error {
	if mode&os.ModeSymlink != 0 {
		return nil
	}
	return os.Chmod(name, mode)
}

func Lchtimes(name string, mode os.FileMode, atime, mtime time.Time) error {
	if mode&os.ModeSymlink != 0 {
		return nil
	}
	return os.Chtimes(name, atime, mtime)
}

func Lchown(name string, uid, gid int) error {
	return nil
}

func RedirectStderr(f *os.File) error {
	err := windows.SetStdHandle(windows.STD_ERROR_HANDLE, windows.Handle(f.Fd()))
	os.Stderr = f
	return err
}

func CountOpenFDs() int {
	return -1
}

func WatchResizeSignal(c chan os.Signal) {}

var (
	modMsvcrt   = syscall.NewLazyDLL("msvcrt.dll")
	procSetMode = modMsvcrt.NewProc("_setmode")
)
const _O_BINARY = 0x8000

func InitTerminalOS() {
	windows.SetConsoleOutputCP(65001)
	windows.SetConsoleCP(65001)
	procSetMode.Call(uintptr(0), uintptr(_O_BINARY))
	procSetMode.Call(uintptr(1), uintptr(_O_BINARY))
	procSetMode.Call(uintptr(2), uintptr(_O_BINARY))

	hOut, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	if err == nil {
		var mode uint32
		if err := windows.GetConsoleMode(hOut, &mode); err == nil {
			mode |= windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING | windows.ENABLE_WRAP_AT_EOL_OUTPUT
			windows.SetConsoleMode(hOut, mode)
		}
	}
}

func GetPlatformTimes(info os.FileInfo) (atime, ctime time.Time, uid, gid int, winAttrs uint32, devMajor, devMinor int64) {
	if stat, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		atime = time.Unix(0, stat.LastAccessTime.Nanoseconds())
		ctime = time.Unix(0, stat.CreationTime.Nanoseconds())
		winAttrs = stat.FileAttributes
	}
	return
}

func GetHardLinkKey(fi os.FileInfo) (string, bool) {
	return "", false
}

func Mknod(name string, mode uint32, major, minor int64) error {
	return nil
}

func Llistxattr(path string, dest []byte) (sz int, err error) {
	return 0, nil
}

func Lgetxattr(path string, attr string, dest []byte) (sz int, err error) {
	return 0, nil
}

func Lsetxattr(path string, attr string, data []byte, flags int) error {
	return nil
}

func ApplyNtfsAcl(path string, acl []byte) error {
	return nil
}

func ApplyPlatformAttributes(path string, winAttrs uint32) error {
	if winAttrs != 0 {
		ptr, err := syscall.UTF16PtrFromString(path)
		if err == nil {
			return syscall.SetFileAttributes(ptr, winAttrs)
		}
	}
	return nil
}

func LookupUser(name string) (int, error) {
	return -1, errors.New("not supported")
}

func LookupGroup(name string) (int, error) {
	return -1, errors.New("not supported")
}