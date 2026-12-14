package filesystem

import (
	"context"
	"io"
)

type Factory interface {
	New(ctx context.Context) (System, error)
}

type System interface {
	Close() error
	Exists(fileKey string) (bool, error)
	Upload(content []byte, fileKey string) error
	GetReader(fileKey string) (io.ReadCloser, error)
}

type Filesystem struct {
	factory Factory
}

func NewFilesystem(factory Factory) *Filesystem {
	return &Filesystem{
		factory: factory,
	}
}

func (f *Filesystem) New(ctx context.Context) (System, error) {
	return f.factory.New(ctx)
}
