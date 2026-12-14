package bob_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/earthboundkid/assert"
	"github.com/spotlightpa/groundhog/internal/bob"
)

func TestBob(t *testing.T) {
	be := assert.FailsNow(t)
	buildPath := filepath.Join(be.ArtifactDir(), "build")

	b := &bob.Builder{
		GitURL:    "https://github.com/spotlightpa/poor-richard.git",
		RepoPath:  os.Getenv("REPO_PATH"),
		BuildPath: buildPath,
		Stderr:    t.Output(),
		Stdout:    t.Output(),
	}
	if b.RepoPath == "" {
		tmp := filepath.Join(be.ArtifactDir(), "repo")
		b.RepoPath = filepath.Join(tmp, "poor-richard")
		b.CloneAndInstall()
	}
	manager := bob.New(t.Context(), b)

	id1 := manager.NewBuild("content/news/2026-01-01-blah.md", `+++
title = "blah"
+++

content goes here
`)
	id2 := manager.NewBuild("content/news/2026-01-01-blah.md", `+++
title = "blah"
+++

content goes here
`)
	status := manager.Status(id1)
	for {
		if status.Done {
			break
		}
		time.Sleep(100 * time.Millisecond)
		status = manager.Status(id1)
	}
	be.NilError(status.Error)
	be.OK(os.Stat(filepath.Join(buildPath, string(id1), "public", "news", "2026", "01", "blah", "index.html")))

	status = manager.Status(id2)
	be.NotOK(os.Stat(filepath.Join(buildPath, string(id2), "public", "news", "2026", "01", "blah", "index.html")))
	for {
		if status.Done {
			break
		}
		time.Sleep(100 * time.Millisecond)
		status = manager.Status(id2)
	}
	be.NilError(status.Error)
	be.OK(os.Stat(filepath.Join(buildPath, string(id2), "public", "news", "2026", "01", "blah", "index.html")))

}
