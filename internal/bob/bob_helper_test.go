package bob

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/earthboundkid/assert"
)

var (
	once    sync.Once
	builder *Builder
)

func GetTestBuilder(t *testing.T) *Builder {
	be := assert.FailsNow(t)
	once.Do(func() {
		buildPath := filepath.Join(be.ArtifactDir(), "build")
		b := &Builder{
			GitURL:    "https://github.com/spotlightpa/poor-richard.git",
			RepoPath:  os.Getenv("REPO_PATH"),
			BuildPath: buildPath,
		}
		if b.RepoPath == "" {
			tmp := filepath.Join(be.ArtifactDir(), "repo")
			b.RepoPath = filepath.Join(tmp, "poor-richard")
			if b, err := b.CloneAndInstall(t.Context()); err != nil {
				t.Fatalf("Failed cloning: %s", b)
			}
		}
		builder = b
	})
	be.Helper()
	be.Truthy(builder)
	return builder
}
