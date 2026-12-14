package fileutil_test

import (
	crand "crypto/rand"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/earthboundkid/assert"
	"github.com/spotlightpa/groundhog/internal/fileutil"
)

func TestDirSize(t *testing.T) {
	be := assert.FailsNow(t)
	tmp := be.TempDir()
	total := int64(0)
	for i := range 1_000 {
		size := rand.N[int64](1 << 20)
		data := make([]byte, size)
		crand.Read(data)
		be.NilError(os.WriteFile(filepath.Join(tmp, fmt.Sprintf("%d.junk", i)), data, 0644))
		total += size
	}
	got := be.OK(fileutil.DirSize(tmp))
	be.Equal(got, total)
}

func TestAccessTime(t *testing.T) {
	be := assert.FailsNow(t)
	// Create a file
	path := filepath.Join(be.TempDir(), "test.junk")
	be.NilError(os.WriteFile(path, nil, 0644))
	// access time is +/- 1s
	atime := be.OK(fileutil.AccessTime(path))
	be.
		True(atime.Before(time.Now())).
		True(atime.After(time.Now().Add(-1 * time.Second)))
	// set access time to arbitrary date
	date := time.Date(2001, time.March, 2, 4, 5, 6, 0, time.UTC)
	be.
		NilError(os.Chtimes(path, date, time.Time{})).
		True(be.OK(fileutil.AccessTime(path)).Equal(date))
	// reading file updates access time
	be.OK(os.ReadFile(path))
	be.
		True(atime.Before(time.Now())).
		True(atime.After(time.Now().Add(-1 * time.Second)))
}
