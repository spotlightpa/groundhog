package bob

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

type ID string

type Builder struct {
	GitURL, RepoPath, BuildPath string
	Stderr, Stdout              io.Writer
}

//go:embed clone-and-install.sh
var cloneAndInstallScript string

func (b *Builder) CloneAndInstall() error {
	cmd := exec.Command("sh", "-c", cloneAndInstallScript)
	cmd.Env = append(os.Environ(), "GIT_URL="+b.GitURL, "REPO_DIR="+b.RepoPath)
	cmd.Stdin = nil
	cmd.Stdout = b.Stdout
	cmd.Stderr = b.Stderr
	return cmd.Run()
}

//go:embed pull-and-build.sh
var pullAndBuildScript string

func (b *Builder) Build(id ID, path, data string) error {
	buildDir, err := filepath.Abs(filepath.Join(b.BuildPath, string(id)))
	if err != nil {
		return fmt.Errorf("Build abspath: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(buildDir, filepath.Dir(path)), 0777); err != nil {
		return fmt.Errorf("Build mkdir: %w", err)
	}
	if err := os.WriteFile(filepath.Join(buildDir, path), []byte(data), 0644); err != nil {
		return fmt.Errorf("Build write data: %w", err)
	}
	cmd := exec.Command("sh", "-c", pullAndBuildScript)
	cmd.Env = append(os.Environ(), "REPO_DIR="+b.RepoPath, "BUILD_DIR="+buildDir)
	cmd.Stdin = nil
	cmd.Stdout = b.Stdout
	cmd.Stderr = b.Stderr
	cmd.Dir = b.RepoPath
	return cmd.Run()
}
