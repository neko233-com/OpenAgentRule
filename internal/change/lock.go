package change

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var errLocked = errors.New("change state is locked by another agent")

type changeLock struct {
	path      string
	token     string
	stopHeart chan struct{}
	stopped   chan struct{}
	heartOn   bool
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
			lock := &changeLock{path: path, token: token, stopHeart: make(chan struct{}), stopped: make(chan struct{})}
			if err := lock.touch(); err != nil {
				lock.release()
				return nil, err
			}
			lock.heartOn = true
			go lock.heartbeat()
			return lock, nil
		}
		if !os.IsExist(err) && !os.IsPermission(err) {
			return nil, err
		}
		if _, ok := staleLockToken(path); ok {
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

func (lock *changeLock) touch() error {
	if err := os.WriteFile(filepath.Join(lock.path, "owner"), []byte(lock.token), 0o600); err != nil {
		return err
	}
	return writeJSON(filepath.Join(lock.path, "heartbeat"), map[string]string{
		"token": lock.token,
		"time":  time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (lock *changeLock) heartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	defer close(lock.stopped)
	for {
		select {
		case <-ticker.C:
			if err := lock.touch(); err != nil {
				return
			}
		case <-lock.stopHeart:
			return
		}
	}
}

func staleLockToken(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() || time.Since(info.ModTime()) <= 2*time.Minute {
		return "", false
	}
	ownerBytes, err := os.ReadFile(filepath.Join(path, "owner"))
	if err != nil {
		return "", false
	}
	owner := strings.TrimSpace(string(ownerBytes))
	if owner == "" {
		return "", false
	}
	heartbeatBytes, err := os.ReadFile(filepath.Join(path, "heartbeat"))
	if os.IsNotExist(err) {
		// Version 0.1 locks only had an owner file. Their directory mtime is the
		// best available liveness signal.
		return owner, true
	}
	if err != nil {
		return "", false
	}
	var heartbeat struct {
		Token string `json:"token"`
	}
	if json.Unmarshal(heartbeatBytes, &heartbeat) != nil || heartbeat.Token != owner {
		return "", false
	}
	heartbeatInfo, err := os.Stat(filepath.Join(path, "heartbeat"))
	if err != nil || time.Since(heartbeatInfo.ModTime()) <= 2*time.Minute {
		return "", false
	}
	return owner, true
}

func (lock *changeLock) moveTo(newDir string) {
	if lock == nil {
		return
	}
	if lock.heartOn {
		close(lock.stopHeart)
		<-lock.stopped
		lock.heartOn = false
	}
	lock.path = filepath.Join(newDir, ".oar-lock")
}

func (lock *changeLock) release() {
	if lock == nil {
		return
	}
	if lock.heartOn {
		close(lock.stopHeart)
		<-lock.stopped
		lock.heartOn = false
	}
	owner, err := os.ReadFile(filepath.Join(lock.path, "owner"))
	if err == nil && strings.TrimSpace(string(owner)) == lock.token {
		_ = os.RemoveAll(lock.path)
	}
}

func withChangeLock(dir string, fn func(*changeLock) error) error {
	lock, err := acquireChangeLock(dir, 10*time.Second)
	if err != nil {
		return err
	}
	defer lock.release()
	return fn(lock)
}

// withChangeAndProjectLock establishes the global lock order used by every
// operation that touches both a single change and project history/specs.
func withChangeAndProjectLock(projectDir, changeDir string, fn func(*changeLock) error) error {
	return withChangeLock(changeDir, func(change *changeLock) error {
		return withProjectLock(projectDir, func() error { return fn(change) })
	})
}

func withProjectLock(projectDir string, fn func() error) error {
	lock, err := acquireLock(filepath.Join(projectDir, ".oar-project-lock"), 10*time.Second)
	if err != nil {
		return err
	}
	defer lock.release()
	return fn()
}
