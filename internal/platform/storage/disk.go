package storage

import (
	"context"
	"io"
	"os"
	"path/filepath"
)

// Disk stores objects as files under a root directory (dev backend).
type Disk struct {
	root string
}

func NewDisk(root string) (*Disk, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Disk{root: root}, nil
}

// path maps an opaque key to a filesystem path, guarding against traversal
// (Clean on a rooted key collapses any "..").
func (d *Disk) path(key string) string {
	return filepath.Join(d.root, filepath.Clean("/"+key))
}

func (d *Disk) Save(_ context.Context, key string, r io.Reader) error {
	p := d.path(key)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	return err
}

func (d *Disk) Open(_ context.Context, key string) (io.ReadCloser, error) {
	return os.Open(d.path(key))
}
