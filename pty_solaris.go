//go:build solaris || illumos
package platform

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/unix"
)

type SolarisPTY struct {
	Master    *os.File
	Slave     *os.File
	Name      string
	Cmd       *exec.Cmd
	shellPgrp int
}

func NewPTY() (*SolarisPTY, error) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}

	var stat unix.Stat_t
	err = unix.Fstat(int(master.Fd()), &stat)
	if err != nil {
		master.Close()
		return nil, err
	}
	minor := unix.Minor(stat.Rdev)
	slaveName := fmt.Sprintf("/dev/pts/%d", minor)

	slave, err := os.OpenFile(slaveName, os.O_RDWR, 0)
	if err != nil {
		master.Close()
		return nil, err
	}

	const I_PUSH = 0x5302
	if err := unix.IoctlSetString(int(slave.Fd()), I_PUSH, "ptem"); err != nil {
		slave.Close()
		master.Close()
		return nil, err
	}
	if err := unix.IoctlSetString(int(slave.Fd()), I_PUSH, "ldterm"); err != nil {
		slave.Close()
		master.Close()
		return nil, err
	}
	if err := unix.IoctlSetString(int(slave.Fd()), I_PUSH, "ttcompat"); err != nil {
		slave.Close()
		master.Close()
		return nil, err
	}

	return &SolarisPTY{
		Master: master,
		Slave:  slave,
		Name:   slaveName,
	}, nil
}

func (p *SolarisPTY) Read(buf []byte) (int, error)  { return p.Master.Read(buf) }
func (p *SolarisPTY) Write(buf []byte) (int, error) { return p.Master.Write(buf) }

func (p *SolarisPTY) Close() error {
	if p.Cmd != nil && p.Cmd.Process != nil {
		_ = unix.Kill(-p.Cmd.Process.Pid, unix.SIGKILL)
		p.Cmd.Process.Kill()
	}
	var err1, err2 error
	if p.Slave != nil {
		err1 = p.Slave.Close()
	}
	if p.Master != nil {
		err2 = p.Master.Close()
	}
	if err1 != nil {
		return err1
	}
	return err2
}

func (p *SolarisPTY) SetSize(cols, rows int) {
	ws := &unix.Winsize{Row: uint16(rows), Col: uint16(cols)}
	_ = unix.IoctlSetWinsize(int(p.Master.Fd()), unix.TIOCSWINSZ, ws)
}

func (p *SolarisPTY) Wait() error {
	if p.Cmd == nil {
		return nil
	}
	return p.Cmd.Wait()
}

func (p *SolarisPTY) Run(name string, args ...string) error {
	p.Cmd = exec.Command(name, args...)
	p.Cmd.Stdin = p.Slave
	p.Cmd.Stdout = p.Slave
	p.Cmd.Stderr = p.Slave
	p.Cmd.Env = append(os.Environ(), "F4_NESTED=1")
	p.Cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
	p.SetSize(80, 24)
	err := p.Cmd.Start()
	if err == nil {
		p.shellPgrp, _ = unix.Getpgid(p.Cmd.Process.Pid)
	}
	return err
}

func (p *SolarisPTY) IsBusy() bool {
	pgrp, err := unix.IoctlGetInt(int(p.Master.Fd()), unix.TIOCGPGRP)
	if err != nil {
		return false
	}
	return pgrp != p.shellPgrp
}

func getSystemShellOS() string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		return "/bin/sh"
	}
	return shell
}