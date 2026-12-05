package groundhogapp

import (
	"archive/zip"
	"context"
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/spotlightpa/groundhog/internal/sfcache"
)

func NewZipCache() *sfcache.Cache[fs.FS] {
	// TODO Fix me
	return sfcache.New(1, func(ctx context.Context, key string) (fsys fs.FS, err error) {
		zr, err := zip.OpenReader(fmt.Sprintf("testdata/%s.zip", key))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		mapfs := make(fstest.MapFS)
		err = fs.WalkDir(zr, "public", func(zippath string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := fs.ReadFile(zr, zippath)
			if err != nil {
				return err
			}
			urlpath := strings.TrimPrefix(zippath, "public/")
			mapfs[urlpath] = &fstest.MapFile{Data: data}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return mapfs, nil
	})
}
