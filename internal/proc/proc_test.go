package proc

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// proc.Start never reaps its children (see the zombie note in Start),
// so inside tests the test process itself must: killed daemons would
// otherwise stay zombies and alive() would report them running forever.
func TestMain(m *testing.M) {
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			default:
			}
			var ws syscall.WaitStatus
			_, err := syscall.Wait4(-1, &ws, syscall.WNOHANG, nil)
			if err != nil {
				time.Sleep(20 * time.Millisecond)
			}
		}
	}()
	code := m.Run()
	close(done)
	os.Exit(code)
}

func TestRotateIfLarge(t *testing.T) {
	t.Run("under cap leaves the file alone", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "daemon.log")
		if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		rotateIfLarge(path, 1024)
		data, err := os.ReadFile(path)
		if err != nil || string(data) != "hello" {
			t.Fatalf("log mutated: %q err=%v", data, err)
		}
		if _, err := os.Stat(path + ".1"); !os.IsNotExist(err) {
			t.Fatalf("unexpected rotated file: %v", err)
		}
	})

	t.Run("over cap rotates to .1", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "daemon.log")
		want := strings.Repeat("x", 4096)
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		rotateIfLarge(path, 1024)
		data, err := os.ReadFile(path + ".1")
		if err != nil || string(data) != want {
			t.Fatalf(".1 content wrong: len=%d err=%v", len(data), err)
		}
		// The live path ceases to exist; the caller's next open recreates it.
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("live log still present after rotation: %v", err)
		}
	})

	t.Run("stale .1 is replaced", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "daemon.log")
		if err := os.WriteFile(path+".1", []byte("old-generation"), 0o644); err != nil {
			t.Fatal(err)
		}
		want := strings.Repeat("y", 4096)
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		rotateIfLarge(path, 1024)
		data, err := os.ReadFile(path + ".1")
		if err != nil || string(data) != want {
			t.Fatalf("stale .1 survived: %q err=%v", string(data[:min(len(data), 20)]), err)
		}
	})

	t.Run("missing file is a no-op", func(t *testing.T) {
		rotateIfLarge(filepath.Join(t.TempDir(), "absent.log"), 1024)
	})

	t.Run("non-positive cap is a no-op", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "daemon.log")
		if err := os.WriteFile(path, []byte(strings.Repeat("z", 4096)), 0o644); err != nil {
			t.Fatal(err)
		}
		rotateIfLarge(path, 0)
		rotateIfLarge(path, -1)
		if _, err := os.Stat(path + ".1"); !os.IsNotExist(err) {
			t.Fatalf("rotated despite disabled cap: %v", err)
		}
	})
}

func TestStartRotatesOversizedLog(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "daemon.log")
	want := strings.Repeat("q", 4096)
	if err := os.WriteFile(logPath, []byte(want), 0o644); err != nil {
		t.Fatal(err)
	}
	pidPath := filepath.Join(dir, "daemon.pid")

	oldCap := maxDaemonLogBytes
	maxDaemonLogBytes = 1024
	t.Cleanup(func() { maxDaemonLogBytes = oldCap })

	if err := Start("/bin/sleep", []string{"30"}, pidPath, logPath); err != nil {
		t.Fatal(err)
	}
	if err := Stop(pidPath, "/bin/sleep"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(logPath + ".1")
	if err != nil || string(data) != want {
		t.Fatalf("Start did not rotate the oversized log: len=%d err=%v", len(data), err)
	}
}

func TestStartRotatesButKeepsAppendingWhenUnderCap(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "daemon.log")
	if err := os.WriteFile(logPath, []byte("keep-me"), 0o644); err != nil {
		t.Fatal(err)
	}
	pidPath := filepath.Join(dir, "daemon.pid")

	if err := Start("/bin/sleep", []string{"30"}, pidPath, logPath); err != nil {
		t.Fatal(err)
	}
	if err := Stop(pidPath, "/bin/sleep"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(logPath)
	if err != nil || !strings.HasPrefix(string(data), "keep-me") {
		t.Fatalf("under-cap log was rotated away: %q err=%v", string(data), err)
	}
}
