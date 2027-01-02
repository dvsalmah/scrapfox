package gitguard

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ErrNotGitRepo menandakan direktori target bukan repository git.
var ErrNotGitRepo = errors.New("bukan repository git")

// ErrDirtyWorktree menandakan ada perubahan yang belum di-commit di repository git.
var ErrDirtyWorktree = errors.New("terdapat perubahan yang belum di-commit")

// EnsureClean memastikan dir adalah repository git yang bersih (tidak ada
// perubahan yang belum di-commit). Jika force bernilai true, pemeriksaan dilewati.
func EnsureClean(dir string, force bool) error {
	if force {
		return nil
	}

	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("periksa direktori %s: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("path %s bukan direktori", dir)
	}

	inRepo, err := isGitRepo(dir)
	if err != nil {
		return fmt.Errorf("cek repository git %s: %w", dir, err)
	}
	if !inRepo {
		return fmt.Errorf("%w di %s; gunakan --force untuk melewati guard git", ErrNotGitRepo, dir)
	}

	dirty, err := hasUncommittedChanges(dir)
	if err != nil {
		return fmt.Errorf("cek git status %s: %w", dir, err)
	}
	if dirty {
		return fmt.Errorf("%w di %s; commit terlebih dahulu atau gunakan --force", ErrDirtyWorktree, dir)
	}

	return nil
}

func isGitRepo(dir string) (bool, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return false, nil
		}
		return false, err
	}

	return strings.TrimSpace(stdout.String()) == "true", nil
}

func hasUncommittedChanges(dir string) (bool, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("git", "-C", dir, "status", "--porcelain")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return false, fmt.Errorf("%w: %s", err, msg)
		}
		return false, err
	}

	return strings.TrimSpace(stdout.String()) != "", nil
}
