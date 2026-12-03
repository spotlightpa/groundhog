package zipcache

import (
	"archive/zip"
	"bytes"
	"context"

	lru "github.com/hashicorp/golang-lru/v2"
	"gocloud.dev/blob"
	"golang.org/x/sync/singleflight"
)

type ZipCache struct {
	bucket *blob.Bucket
	lru    *lru.Cache[string, *zip.Reader]
	sf     singleflight.Group
}

func New(b *blob.Bucket, size int) (*ZipCache, error) {
	l, err := lru.New[string, *zip.Reader](size)
	if err != nil {
		return nil, err
	}
	return &ZipCache{bucket: b, lru: l}, nil
}

func (c *ZipCache) Get(ctx context.Context, key string) (*zip.Reader, error) {
	if zr, ok := c.lru.Get(key); ok {
		return zr, nil
	}
	v, err, _ := c.sf.Do(key, func() (any, error) {
		if zr, ok := c.lru.Get(key); ok {
			return zr, nil
		}
		data, err := c.bucket.ReadAll(context.WithoutCancel(ctx), key)
		if err != nil {
			return nil, err
		}
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		c.lru.Add(key, zr)
		return zr, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*zip.Reader), nil
}
