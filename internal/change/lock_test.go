package change

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFreshHeartbeatPreventsStaleLockTakeover(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".oar-lock")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-10 * time.Minute)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	lock := &changeLock{path: path, token: "owner-token"}
	if err := lock.touch(); err != nil {
		t.Fatal(err)
	}
	if _, stale := staleLockToken(path); stale {
		t.Fatal("fresh heartbeat was treated as stale")
	}
}

func TestMismatchedHeartbeatDoesNotAllowTakeover(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".oar-lock")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-10 * time.Minute)
	if err := os.WriteFile(filepath.Join(path, "owner"), []byte("new-owner"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "heartbeat"), []byte(`{"token":"old-owner"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if _, stale := staleLockToken(path); stale {
		t.Fatal("mismatched owner and heartbeat allowed unsafe takeover")
	}
}
