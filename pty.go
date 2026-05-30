package platform

import (
	"io"
)

type PtyBackend interface {
	io.ReadWriter
	io.Closer
	SetSize(cols, rows int)
	Wait() error
	Run(name string, args ...string) error
	IsBusy() bool
}

func GetSystemShell() string {
	return getSystemShellOS()
}