package change

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var errLocked = errors.New("change state is locked by another agent")

type changeLock struct {
	path  string
	token string
}

func newLockToken() string {
	return fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UTC().UnixNano())
}

func acquireLock(path string, timeout time.Duration) (*changeLock, error) {
	token := newLockToken()
	deadline := time.Now().Add(timeout)
	for {
		err := os.Mkdir(path, 0o700)
		if err == nil {
			lock := &changeLock{path: path, token: token}
			if err := os.WriteFile(filepath.Join(path, "owner"), []byte(token), 0o600); err != nil {
				lock.release()
				return nil, err
			}
			return lock, nil
		}
		if !os.IsExist(err) && !os.IsPermission(err) {
			return nil, err
		}
		if info, statErr := os.Stat(path); statErr == nil && info.IsDir() && time.Since(info.ModTime()) > 2*time.Minute {
			quarantine := path + "-stale-" + token
			if renameErr := os.Rename(path, quarantine); renameErr == nil {
				_ = os.RemoveAll(quarantine)
				continue
			}
		}
		if time.Now().After(deadline) {
			return nil, errLocked
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func acquireChangeLock(dir string, timeout time.Duration) (*changeLock, error) {
	return acquireLock(filepath.Join(dir, ".oar-lock"), timeout)
}

func (lock *changeLock) release() {
	if lock == nil {
		return
	}
	owner, err := os.ReadFile(filepath.Join(lock.path, "owner"))
	if err == nil && strings.TrimSpace(string(owner)) == lock.token {
		_ = os.RemoveAll(lock.path)
	}
}

func withChangeLock(dir string, fn func() error) error {
	lock, err := acquireChangeLock(dir, 3*time.Second)
	if err != nil {
		return err
	}
	defer lock.release()
	return fn()
}

func withProjectLock(projectDir string, fn func() error) error {
	lock, err := acquireLock(filepath.Join(projectDir, ".oar-project-lock"), 10*time.Second)
	if err != nil {
		return err
	}
	defer lock.release()
	return fn()
}
