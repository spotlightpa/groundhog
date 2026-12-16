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
	b := bob.GetTestBuilder(t)
	be.OK(b.CloneAndInstall(t.Context()))
	be.OK(os.Stat(filepath.Join(b.RepoPath, "README.md")))
}

func TestBuild(t *testing.T) {
	be := assert.FailsNow(t)
	b := bob.GetTestBuilder(t)
	be.OK(b.Build(t.Context(), "abc123", "content/news/2026-01-01-blah.md",
		`+++
title = "blah"
+++

content goes here
`))
	be.OK(os.Stat(filepath.Join(b.BuildPath, "abc123", "public", "news", "2026", "01", "blah", "index.html")))
}
