package bob

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type ID string

type Builder struct {
	GitURL, RepoPath, BuildPath string
}

//go:embed clone-and-install.sh
var cloneAndInstallScript string

func (b *Builder) CloneAndInstall(ctx context.Context) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", cloneAndInstallScript)
	cmd.Env = append(os.Environ(), "GIT_URL="+b.GitURL, "REPO_DIR="+b.RepoPath)
	return cmd.CombinedOutput()
}

//go:embed pull-and-build.sh
var pullAndBuildScript string

func (b *Builder) Build(ctx context.Context, id ID, path, data string) ([]byte, error) {
	buildDir, err := filepath.Abs(filepath.Join(b.BuildPath, string(id)))
	if err != nil {
		return nil, fmt.Errorf("Build abspath: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(buildDir, filepath.Dir(path)), 0777); err != nil {
		return nil, fmt.Errorf("Build mkdir: %w", err)
	}
	if err := os.WriteFile(filepath.Join(buildDir, path), []byte(data), 0644); err != nil {
		return nil, fmt.Errorf("Build write data: %w", err)
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", pullAndBuildScript)
	cmd.Env = append(os.Environ(), "REPO_DIR="+b.RepoPath, "BUILD_DIR="+buildDir)
	cmd.Dir = b.RepoPath
	return cmd.CombinedOutput()
}
