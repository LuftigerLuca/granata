// Package storage keeps the uploaded files in one directory.
package storage

import (
	"errors"
	"fmt"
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

// Read returns the content of a file.
func (d *Dir) Read(name string) ([]byte, error) { return d.root.ReadFile(name) }

// Remove deletes a file. A file that does not exist is fine.
func (d *Dir) Remove(name string) error {
	if err := d.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
