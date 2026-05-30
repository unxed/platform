# Go Unified Platform Abstraction Layer

A lightweight, pure-Go platform abstraction package designed to unify system-level interactions across diverse operating systems (Linux, macOS, Windows, FreeBSD, OpenBSD, NetBSD, DragonFly, Solaris, Illumos).

This package isolates platform-specific quirks (such as PTY management, file times extraction, hidden file attributes, extended attributes, and credentials lookup) into a single, clean, testable boundary.

## Features

- **PtyBackend**: Cross-platform pseudo-terminal (PTY) interface, unifying Unix PTYs, macOS TIOCPTYGNAME, BSD PTMGET, Solaris STREAMS, and Windows ConPTY.
- **Unified File Metadata**: Extracted platform-specific structures for creation time, last access time, ownership (UID/GID), and file permissions.
- **Extended Attributes & ACLs**: Support for POSIX xattrs (Lgetxattr, Lsetxattr) and Windows Security Descriptors (NTFS ACLs).
- **Utility Methods**: Platform-neutral functions for hidden file detection, Named Pipe (FIFO) creation, stderr redirection, open FD tracking, and Windows privilege adjustments.

## Usage

```go
import "github.com/unxed/platform"

// 1. Get Platform Times
info, _ := os.Stat("file.txt")
atime, ctime, uid, gid, winAttrs, _, _ := platform.GetPlatformTimes(info)

// 2. Open a Pseudo-Terminal
pty, err := platform.NewPTY()
if err == nil {
    defer pty.Close()
    pty.SetSize(80, 24)
    pty.Run(platform.GetSystemShell())
}
```