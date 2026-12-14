package bob_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/earthboundkid/assert"
	"github.com/spotlightpa/groundhog/internal/bob"
)

func TestClone(t *testing.T) {
	be := assert.FailsNow(t)
	temp := be.TempDir()
	b := bob.Builder{
		GitURL:   "http://github.com/spotlightpa/poor-richard.git/",
		RepoPath: temp,
		Stderr:   t.Output(),
		Stdout:   t.Output(),
	}
	be.
		NilError(b.CloneAndInstall()).
		OK(os.Stat(filepath.Join(temp, "README.md")))
}

func TestBuild(t *testing.T) {
	be := assert.FailsNow(t)
	repoPath := os.Getenv("REPO_PATH")
	if repoPath == "" {
		be.Skip("REPO_PATH not set")
	}
	buildPath := be.TempDir()

	b := bob.Builder{
		RepoPath:  repoPath,
		BuildPath: buildPath,
		Stderr:    t.Output(),
		Stdout:    t.Output(),
	}
	be.
		NilError(b.Build("abc123", "content/news/2026-01-01-blah.md",
			`+++
title = "blah"
+++

content goes here
`))
	be.OK(os.Stat(filepath.Join(buildPath, "abc123", "public", "news", "2026", "01", "blah", "index.html")))
}
