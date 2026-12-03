package zipcache_test

import (
	"archive/zip"
	"bytes"
	crand "crypto/rand"
	"io"
	"io/fs"
	"testing"

	"github.com/earthboundkid/assert"
	"github.com/spotlightpa/groundhog/internal/zipcache"
	"gocloud.dev/blob"
	_ "gocloud.dev/blob/memblob"
)

func TestZipCacheEviction(t *testing.T) {
	be := assert.FailsNow(t)
	const payloadSize = 1 << 20 // 1 MiB of incompressible data per archive
	makeZip := func() []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w := be.OK(zw.CreateHeader(&zip.FileHeader{Name: "data.bin", Method: zip.Store}))
		payload := make([]byte, payloadSize)
		be.OK(crand.Read(payload))
		be.OK(w.Write(payload))
		be.NilError(zw.Close())

		return buf.Bytes()
	}

	ctx := t.Context()

	b := be.OK(blob.OpenBucket(ctx, "mem://"))
	defer b.Close()
	files := []string{"a.zip", "b.zip", "c.zip"}
	for _, key := range files {
		be.NilError(b.WriteAll(ctx, key, makeZip(), nil))
	}

	zc := be.OK(zipcache.New(b, 2))

	get := func(key string) *zip.Reader { return be.OK(zc.Get(ctx, key)) }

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

	// Identity
	be.Equal(get("a.zip"), get("a.zip"))
	// Difference
	be.NotEqual(get("a.zip"), get("b.zip"))
	// Functionality
	be.NotOK(zc.Get(ctx, "d.zip"))
	f := be.OK(get("a.zip").Open("data.bin"))
	be.EqualLength(be.OK(io.ReadAll(f)), payloadSize)
	be.ErrorIs(be.NotOK(get("a.zip").Open("xxx.bin")), fs.ErrNotExist)
}
