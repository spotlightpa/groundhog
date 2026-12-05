package sfcache_test

import (
	"context"
	crand "crypto/rand"
	"errors"
	"io"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/earthboundkid/assert"
	"github.com/spotlightpa/groundhog/internal/sfcache"
)

func TestZipCacheEviction(t *testing.T) {
	be := assert.FailsNow(t)
	const payloadSize = 1 << 20 // 1 MiB of incompressible data per archive
	makeZip := func() fs.FS {
		payload := make([]byte, payloadSize)
		be.OK(crand.Read(payload))
		fsys := fstest.MapFS{
			"data.bin": &fstest.MapFile{
				Data: payload,
			},
		}
		return fsys
	}

	ctx := t.Context()

	files := []string{"a.zip", "b.zip", "c.zip"}

	zc := sfcache.New(2, func(ctx context.Context, key string) (fsys fs.FS, err error) {
		if !slices.Contains(files, key) {
			return nil, errors.New("bad filename")
		}
		return makeZip(), nil
	})

	get := func(key string) fs.FS { return be.OK(zc.Get(ctx, key)) }

	// Warm A & B in the cache
	get("a.zip")
	get("b.zip")

	// Cached reads of A should not allocate.
	be.Falsey(testing.AllocsPerRun(20, func() { get("a.zip") }))

	// Alternate reads, forcing a cache miss
	i := 0
	be.Truthy(testing.AllocsPerRun(20, func() {
		get(files[i%len(files)])
		i++
	}))

	// Functionality
	be.NotOK(zc.Get(ctx, "d.zip"))
	f := be.OK(get("a.zip").Open("data.bin"))
	be.EqualLength(be.OK(io.ReadAll(f)), payloadSize)
	be.ErrorIs(be.NotOK(get("a.zip").Open("xxx.bin")), fs.ErrNotExist)
}
