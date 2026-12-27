// Package storage keeps the uploaded files in one directory.
package storage

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// Dir is a directory of files. It is an os.Root, so no name leads out of it.
type Dir struct {
	root *os.Root
}

// Open opens the directory and creates it if it does not exist.
func Open(path string) (*Dir, error) {
	if err := os.MkdirAll(path, 0o750); err != nil {
		return nil, fmt.Errorf("create the storage directory: %w", err)
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, fmt.Errorf("open the storage directory: %w", err)
	}
	return &Dir{root: root}, nil
}

// Close releases the directory.
func (d *Dir) Close() error { return d.root.Close() }

// Write stores a file. After a failure a part of it may exist.
func (d *Dir) Write(name string, data []byte) error {
	return d.root.WriteFile(name, data, 0o600)
}

// WriteAt writes a part of a file at the offset. It creates the file if needed.
func (d *Dir) WriteAt(name string, data []byte, offset int64) error {
	file, err := d.root.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.WriteAt(data, offset)
	return errors.Join(err, file.Close())
}

// Open opens a file for reading, for files that are too large for Read.
func (d *Dir) Open(name string) (io.ReadCloser, error) { return d.root.Open(name) }

// Names returns the names of all files.
func (d *Dir) Names() ([]string, error) {
	entries, err := fs.ReadDir(d.root.FS(), ".")
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names, err
}

// Size returns the number of bytes of all files, without those in directories below.
func (d *Dir) Size() (int64, error) {
	entries, err := fs.ReadDir(d.root.FS(), ".")
	var size int64
	for _, entry := range entries {
		// A file that is gone by now does not count.
		if info, err := entry.Info(); err == nil && info.Mode().IsRegular() {
			size += info.Size()
		}
	}
	return size, err
}

// Read returns the content of a file.
func (d *Dir) Read(name string) ([]byte, error) { return d.root.ReadFile(name) }

// Remove deletes a file. A file that does not exist is fine.
func (d *Dir) Remove(name string) error {
	if err := d.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
