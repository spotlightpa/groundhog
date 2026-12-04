package fscache

import (
	"context"
	"io/fs"

	lru "github.com/hashicorp/golang-lru/v2"
	"golang.org/x/sync/singleflight"
)

type Getter func(ctx context.Context, key string) (fsys fs.FS, err error)

type Cache struct {
	lru    *lru.Cache[string, fs.FS]
	getter Getter
	sf     singleflight.Group
}

func New(size int, g Getter) *Cache {
	l, err := lru.New[string, fs.FS](size)
	if err != nil {
		panic(err)
	}
	return &Cache{getter: g, lru: l}
}

func (c *Cache) Get(ctx context.Context, key string) (fs.FS, error) {
	if fsys, ok := c.lru.Get(key); ok {
		return fsys, nil
	}
	v, err, _ := c.sf.Do(key, func() (any, error) {
		if fsys, ok := c.lru.Get(key); ok {
			return fsys, nil
		}
		fsys, err := c.getter(context.WithoutCancel(ctx), key)
		if err != nil {
			return nil, err
		}
		c.lru.Add(key, fsys)
		return fsys, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(fs.FS), nil
}
