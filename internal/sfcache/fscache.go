// Package sfcache has an LRU cache guarded by a x/sync/singleflight group.
package sfcache

import (
	"context"

	lru "github.com/hashicorp/golang-lru/v2"
	"golang.org/x/sync/singleflight"
)

type Getter[T any] func(ctx context.Context, key string) (v T, err error)

type Cache[T any] struct {
	lru    *lru.Cache[string, T]
	getter Getter[T]
	sf     singleflight.Group
}

func New[T any](size int, g Getter[T]) *Cache[T] {
	l, err := lru.New[string, T](size)
	if err != nil {
		panic(err)
	}
	return &Cache[T]{getter: g, lru: l}
}

func (c *Cache[T]) Get(ctx context.Context, key string) (T, error) {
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
		return *new(T), err
	}
	return v.(T), nil
}
