package pbhelper

import (
	"fmt"
	"strings"
)

type FilePathOpts struct {
	Thumb   *FileThumb
	Unknown map[string]string
}

func (f *FilePathOpts) build(path string) string {
	path += "?"

	var opts []string
	if f.Thumb != nil {
		opts = append(opts, f.Thumb.build())
	}

	for k, v := range f.Unknown {
		opts = append(opts, fmt.Sprintf("%s=%s", k, v))
	}

	return path + strings.Join(opts, "&")
}

type FileThumb struct {
	Width  int
	Height int
}

func (f *FileThumb) build() string {
	if f == nil {
		return ""
	}

	return fmt.Sprintf("thumb=%vx%v", f.Width, f.Height)
}

func BuildFilePath(collection, id, filename string, opts ...FilePathOpts) string {
	if filename == "" {
		return ""
	}

	path := "/api/files/" + collection + "/" + id + "/" + filename

	if len(opts) > 0 {
		opt := opts[0]
		path = opt.build(path)
	}

	return path
}
