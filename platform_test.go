package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestIsHidden(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Dot-prefixed file should be hidden on all platforms
	dotFile := filepath.Join(tmpDir, ".hidden_test")
	os.WriteFile(dotFile, []byte("data"), 0644)
	fi, err := os.Stat(dotFile)
	if err != nil {
		t.Fatal(err)
	}

	if !IsHidden(dotFile, ".hidden_test", fi) {
		t.Error("Expected dot-prefixed file to be detected as hidden")
	}

	// 2. Normal file should not be hidden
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

	// Test Lchmod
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

	// Test Lchtimes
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

	// Test Lchown (should not panic; on non-windows it is a syscall, on windows no-op)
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
		// Windows uses SID strings, so LookupUser is unsupported in our platform package
		_, err := LookupUser("Administrator")
		if err == nil {
			t.Error("Expected error for LookupUser on Windows")
		}
		return
	}

	// Test on Unix
	uid, err := LookupUser("root")
	if err != nil {
		t.Skipf("Skipping user lookup test: %v (might be running in an environment without user database)", err)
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
		t.Skipf("Skipping PTY lifecycle test: %v (requires a terminal environment/PTY permissions)", err)
	}
	defer pty.Close()

	shell := GetSystemShell()
	if shell == "" {
		t.Fatal("System shell cannot be empty")
	}

	// Test SetSize does not panic
	pty.SetSize(80, 24)

	// Test IsBusy initial state
	if pty.IsBusy() {
		t.Error("Expected PTY to not be busy initially")
	}
}