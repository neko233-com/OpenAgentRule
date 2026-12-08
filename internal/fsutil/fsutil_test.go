package fsutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrimBOM(t *testing.T) {
	if got := TrimBOM([]byte("\ufeff{\"a\":1}")); string(got) != `{"a":1}` {
		t.Fatalf("BOM not trimmed: %q", got)
	}
	plain := []byte(`{"a":1}`)
	if got := TrimBOM(plain); string(got) != string(plain) {
		t.Fatalf("plain content changed: %q", got)
	}
	if got := TrimBOM(nil); len(got) != 0 {
		t.Fatalf("nil content changed: %q", got)
	}
}

func TestWriteFileCreatesParents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "c.txt")
	if err := WriteFile(path, "hello"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Fatalf("content=%q", data)
	}
}

func TestAtomicWriteFileReplacesContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "spec.md")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AtomicWriteFile(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new" {
		t.Fatalf("content=%q", data)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "spec.md" {
			t.Fatalf("temp file left behind: %s", entry.Name())
		}
	}
}

func TestAtomicWriteFileCreatesNestedDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x", "y", "z.txt")
	if err := AtomicWriteFile(path, []byte("payload")); err != nil {
		t.Fatal(err)
	}
	if !FileExists(path) {
		t.Fatal("file was not created")
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !FileExists(file) {
		t.Fatal("existing file not detected")
	}
	if FileExists(dir) {
		t.Fatal("directory must not count as a file")
	}
	if FileExists(filepath.Join(dir, "missing")) {
		t.Fatal("missing file reported as existing")
	}
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.bin")
	if err := os.WriteFile(source, []byte("binary"), 0o644); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(dir, "nested", "copy.bin")
	if err := CopyFile(source, destination); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "binary" {
		t.Fatalf("copied content=%q", data)
	}
	if err := CopyFile(filepath.Join(dir, "nope.bin"), destination); err == nil {
		t.Fatal("copying a missing source must fail")
	}
}

func TestEnsureDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "one", "two")
	if err := EnsureDirectory(dir); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("directory not created: %v", err)
	}
	if err := EnsureDirectory(dir); err != nil {
		t.Fatalf("idempotent ensure failed: %v", err)
	}
	file := filepath.Join(dir, "blocker")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EnsureDirectory(filepath.Join(file, "child")); err == nil {
		t.Fatal("ensuring a directory under a file must fail")
	}
}
