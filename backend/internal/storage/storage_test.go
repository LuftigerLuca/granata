package storage_test

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/storage"
)

func TestFilesAreStoredReadAndRemoved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "media")
	dir, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()

	if err := dir.Write("a.webp", []byte("content")); err != nil {
		t.Fatal(err)
	}
	if got, err := dir.Read("a.webp"); err != nil || string(got) != "content" {
		t.Errorf("Read() = %q, %v", got, err)
	}
	if err := dir.Remove("a.webp"); err != nil {
		t.Errorf("Remove() = %v", err)
	}
	if _, err := dir.Read("a.webp"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read() after removing = %v, want fs.ErrNotExist", err)
	}
	if err := dir.Remove("a.webp"); err != nil {
		t.Errorf("removing a missing file = %v, want nil", err)
	}
}

func TestALargeFileIsWrittenInParts(t *testing.T) {
	dir, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()

	for offset, part := range map[int64]string{0: "first ", 6: "second"} {
		if err := dir.WriteAt("a", []byte(part), offset); err != nil {
			t.Fatal(err)
		}
	}
	file, err := dir.Open("a")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if got, err := io.ReadAll(file); err != nil || string(got) != "first second" {
		t.Errorf("content = %q, %v", got, err)
	}
	if err := dir.Write("b", nil); err != nil {
		t.Fatal(err)
	}
	if got, err := dir.Names(); err != nil || !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Names() = %v, %v", got, err)
	}
}

func TestNoNameLeadsOutOfTheDirectory(t *testing.T) {
	parent := t.TempDir()
	secret := filepath.Join(parent, "secret")
	if err := os.WriteFile(secret, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir, err := storage.Open(filepath.Join(parent, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()

	if _, err := dir.Read("../secret"); err == nil {
		t.Error("Read() left the directory")
	}
	if err := dir.Write("../secret", nil); err == nil {
		t.Error("Write() left the directory")
	}
	if err := dir.WriteAt("../secret", nil, 0); err == nil {
		t.Error("WriteAt() left the directory")
	}
	if _, err := dir.Open("../secret"); err == nil {
		t.Error("Open() left the directory")
	}
	if err := dir.Remove("../secret"); err == nil {
		t.Error("Remove() left the directory")
	}
	if _, err := os.Stat(secret); err != nil {
		t.Errorf("the file outside is gone: %v", err)
	}
}

func TestOpenFailures(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.Open(filepath.Join(file, "media")); err == nil {
		t.Error("Open() below a file = nil, want an error")
	}

	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.Open(locked); err == nil {
		t.Error("Open() without permission = nil, want an error")
	}
}

func TestSizeCountsTheFilesOfTheDirectory(t *testing.T) {
	path := t.TempDir()
	dir, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	below, err := storage.Open(filepath.Join(path, "demos"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = below.Close() }()
	if err := errors.Join(dir.Write("a", []byte("123")), dir.Write("b", []byte("4567")), below.Write("c", []byte("89"))); err != nil {
		t.Fatal(err)
	}

	if size, err := dir.Size(); err != nil || size != 7 {
		t.Errorf("Size() = %d, %v, want 7", size, err)
	}
	_ = dir.Close()
	if _, err := dir.Size(); err == nil {
		t.Error("Size() of a closed directory = nil, want an error")
	}
}
