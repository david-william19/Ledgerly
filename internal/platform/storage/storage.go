// Package storage abstracts file persistence so the app can use local disk in
// dev and an S3-compatible backend in prod without changing callers.
package storage

import (
	"context"
	"io"
)

type Storage interface {
	// Save writes the contents of r at the given opaque key.
	Save(ctx context.Context, key string, r io.Reader) error
	// Open returns a reader for the object at key; caller must Close it.
	Open(ctx context.Context, key string) (io.ReadCloser, error)
}
