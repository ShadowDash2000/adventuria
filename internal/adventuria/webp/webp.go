package webp

import (
	"adventuria/internal/adventuria/filesystem"
	"bytes"
	"context"
	"path"
	"runtime"

	"github.com/disintegration/imaging"
	"github.com/kolesa-team/go-webp/v2/encoder"
	"github.com/kolesa-team/go-webp/v2/webp"
	"golang.org/x/sync/semaphore"
	"golang.org/x/sync/singleflight"
)

type WebP struct {
	semaphore *semaphore.Weighted
	pending   *singleflight.Group

	fsysFactory filesystem.Factory
}

func NewWebP(fsys filesystem.Factory) *WebP {
	return &WebP{
		semaphore:   semaphore.NewWeighted(int64(runtime.NumCPU() + 2)),
		pending:     new(singleflight.Group),
		fsysFactory: fsys,
	}
}

func (w *WebP) GetOrCreate(ctx context.Context, imagePath string) (string, error) {
	fsys, err := w.fsysFactory.New(ctx)
	if err != nil {
		return "", err
	}
	defer fsys.Close()

	webpPath := path.Join("webp", imagePath+".webp")

	exists, _ := fsys.Exists(webpPath)
	if exists {
		return webpPath, nil
	}

	ch := w.pending.DoChan(webpPath, func() (any, error) {
		err := w.semaphore.Acquire(ctx, 1)
		if err != nil {
			return nil, err
		}
		defer w.semaphore.Release(1)

		return nil, w.create(fsys, imagePath, webpPath)
	})

	res := <-ch
	if res.Err != nil {
		return imagePath, nil
	}

	return webpPath, nil
}

func (w *WebP) create(fsys filesystem.System, imagePath, webpPath string) error {
	file, err := fsys.GetReader(imagePath)
	if err != nil {
		return err
	}

	img, err := imaging.Decode(file)
	if err != nil {
		_ = file.Close()
		return err
	}

	_ = file.Close()

	options, err := encoder.NewLosslessEncoderOptions(encoder.PresetDefault, 0)
	if err != nil {
		return err
	}

	buf := bytes.NewBuffer(nil)
	err = webp.Encode(buf, img, options)
	if err != nil {
		return err
	}

	err = fsys.Upload(buf.Bytes(), webpPath)
	if err != nil {
		return err
	}

	return nil
}
