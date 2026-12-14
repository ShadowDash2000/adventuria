package repository

import (
	fs "adventuria/internal/adventuria/filesystem"
	"adventuria/pkg/pbtransaction"
	"context"
	"io"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

type PocketBase struct {
	pb core.App
}

func NewRepository(pb core.App) *PocketBase {
	return &PocketBase{pb: pb}
}

func (p *PocketBase) New(ctx context.Context) (fs.System, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, p.pb)

	fsys, err := pb.NewFilesystem()
	if err != nil {
		return nil, err
	}

	fsys.SetContext(ctx)

	return &FileSystemPocketBase{
		fsys: fsys,
	}, nil
}

type FileSystemPocketBase struct {
	fsys *filesystem.System
}

func (f *FileSystemPocketBase) Close() error {
	return f.fsys.Close()
}

func (f *FileSystemPocketBase) Exists(fileKey string) (bool, error) {
	return f.fsys.Exists(fileKey)
}

func (f *FileSystemPocketBase) Upload(content []byte, fileKey string) error {
	return f.fsys.Upload(content, fileKey)
}

func (f *FileSystemPocketBase) GetReader(fileKey string) (io.ReadCloser, error) {
	return f.fsys.GetReader(fileKey)
}
