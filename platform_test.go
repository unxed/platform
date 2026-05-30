package platform

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestIsHidden(t *testing.T) {
	tmpDir := t.TempDir()

	dotFile := filepath.Join(tmpDir, ".hidden_test")
	os.WriteFile(dotFile, []byte("data"), 0644)
	fi, err := os.Stat(dotFile)
	if err != nil {
		t.Fatal(err)
	}

	if !IsHidden(dotFile, ".hidden_test", fi) {
		t.Error("Expected dot-prefixed file to be detected as hidden")
	}

	normalFile := filepath.Join(tmpDir, "normal_test")
	os.WriteFile(normalFile, []byte("data"), 0644)
	fi2, err := os.Stat(normalFile)
	if err != nil {
		t.Fatal(err)
	}

	if IsHidden(normalFile, "normal_test", fi2) {
		t.Error("Expected normal file to not be detected as hidden")
	}
}

func TestGetPlatformTimes(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "time_test.txt")
	os.WriteFile(path, []byte("data"), 0644)

	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	atime, ctime, _, _, _, _, _ := GetPlatformTimes(fi)

	if atime.IsZero() {
		t.Error("Access time should not be zero")
	}
	if ctime.IsZero() {
		t.Error("Status change / Creation time should not be zero")
	}
}

func TestLchmod_Lchtimes_Lchown(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "meta_test.txt")
	os.WriteFile(path, []byte("data"), 0644)

	err := Lchmod(path, 0700)
	if err != nil {
		t.Fatalf("Lchmod failed: %v", err)
	}

	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0700 {
		t.Errorf("Expected permissions 0700, got %o", fi.Mode().Perm())
	}

	newTime := time.Now().Add(-1 * time.Hour).Truncate(time.Second)
	err = Lchtimes(path, 0, newTime, newTime)
	if err != nil {
		t.Fatalf("Lchtimes failed: %v", err)
	}

	fi2, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !fi2.ModTime().Equal(newTime) {
		t.Errorf("Expected modification time %v, got %v", newTime, fi2.ModTime())
	}

	_ = Lchown(path, os.Getuid(), os.Getgid())
}

func TestGetHardLinkKey(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Hardlinks behave differently on Windows")
	}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "target.txt")
	os.WriteFile(target, []byte("data"), 0644)

	link := filepath.Join(tmpDir, "link.txt")
	err := os.Link(target, link)
	if err != nil {
		t.Fatalf("Failed to create hardlink: %v", err)
	}

	fi1, _ := os.Stat(target)
	fi2, _ := os.Stat(link)

	key1, ok1 := GetHardLinkKey(fi1)
	key2, ok2 := GetHardLinkKey(fi2)

	if !ok1 || !ok2 {
		t.Fatal("Expected hardlink keys to be supported on Unix")
	}
	if key1 != key2 {
		t.Errorf("Expected identical hardlink keys, got %q and %q", key1, key2)
	}
}

func TestLookup(t *testing.T) {
	if runtime.GOOS == "windows" {
		_, err := LookupUser("Administrator")
		if err == nil {
			t.Error("Expected error for LookupUser on Windows")
		}
		return
	}

	uid, err := LookupUser("root")
	if err != nil {
		t.Skipf("Skipping user lookup test: %v", err)
	}
	if uid != 0 {
		t.Errorf("Expected UID 0 for root, got %d", uid)
	}

	gid, err := LookupGroup("root")
	if err == nil && gid != 0 {
		t.Logf("Group root GID: %d", gid)
	}
}

func TestPTY_Lifecycle(t *testing.T) {
	pty, err := NewPTY()
	if err != nil {
		t.Skipf("Skipping PTY lifecycle test: %v", err)
	}
	defer pty.Close()

	shell := GetSystemShell()
	if shell == "" {
		t.Fatal("System shell cannot be empty")
	}

	pty.SetSize(80, 24)

	if pty.IsBusy() {
		t.Error("Expected PTY to not be busy initially")
	}
}

func TestRedirectStderr(t *testing.T) {
	oldStderr := os.Stderr

	tmpFile, err := os.CreateTemp("", "stderr_redirect_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	err = RedirectStderr(tmpFile)
	if err != nil {
		t.Fatalf("RedirectStderr failed: %v", err)
	}

	os.Stderr.WriteString("test_redirection_payload")

	_ = RedirectStderr(oldStderr)

	tmpFile.Seek(0, 0)
	data, _ := io.ReadAll(tmpFile)
	if string(data) != "test_redirection_payload" {
		t.Errorf("Expected redirected stderr to contain 'test_redirection_payload', got %q", string(data))
	}
}

func TestCountOpenFDs(t *testing.T) {
	fds := CountOpenFDs()
	if runtime.GOOS == "windows" {
		if fds != -1 {
			t.Errorf("Expected -1 on Windows, got %d", fds)
		}
	} else {
		if fds <= 0 && fds != -1 {
			t.Errorf("Expected positive FDs or -1, got %d", fds)
		}
	}
}

func TestXattrs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("xattrs not supported on Windows")
	}
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "xattr_file.txt")
	os.WriteFile(path, []byte("data"), 0644)

	err := Lsetxattr(path, "user.test", []byte("val"), 0)
	if err != nil {
		t.Skipf("Lsetxattr returned error (unsupported filesystem): %v", err)
	}

	sz, err := Llistxattr(path, nil)
	if err != nil {
		t.Fatalf("Llistxattr size check failed: %v", err)
	}
	if sz <= 0 {
		t.Error("Expected positive size for listed xattrs")
	}

	buf := make([]byte, sz)
	_, err = Llistxattr(path, buf)
	if err != nil {
		t.Fatalf("Llistxattr read failed: %v", err)
	}

	szGet, err := Lgetxattr(path, "user.test", nil)
	if err != nil {
		t.Fatalf("Lgetxattr size check failed: %v", err)
	}
	bufGet := make([]byte, szGet)
	_, err = Lgetxattr(path, "user.test", bufGet)
	if err != nil {
		t.Fatalf("Lgetxattr read failed: %v", err)
	}
	if string(bufGet) != "val" {
		t.Errorf("Expected xattr value 'val', got %q", string(bufGet))
	}
}

func TestMknod(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Mknod not supported on Windows")
	}
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "fifo_dev")

	err := Mknod(path, 0x1000|0600, 0, 0) // S_IFIFO
	if err != nil {
		t.Skipf("Mknod failed (restricted/unsupported): %v", err)
	}

	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeNamedPipe == 0 {
		t.Error("Expected created node to be a named pipe")
	}
}
