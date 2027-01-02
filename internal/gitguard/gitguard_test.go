package gitguard

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEnsureClean(t *testing.T) {
	t.Run("non-git dir rejected without force", func(t *testing.T) {
		dir := t.TempDir()
		err := EnsureClean(dir, false)
		if !errors.Is(err, ErrNotGitRepo) {
			t.Fatalf("expected ErrNotGitRepo, got %v", err)
		}
	})

	t.Run("non-git dir allowed with force", func(t *testing.T) {
		dir := t.TempDir()
		if err := EnsureClean(dir, true); err != nil {
			t.Fatalf("expected nil with force, got %v", err)
		}
	})

	t.Run("non-existent dir returns error without force", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "missing")
		if err := EnsureClean(dir, false); err == nil {
			t.Fatal("expected error for missing dir, got nil")
		}
	})

	t.Run("clean git repo passes", func(t *testing.T) {
		dir := initGitRepo(t)
		if err := EnsureClean(dir, false); err != nil {
			t.Fatalf("expected nil on clean repo, got %v", err)
		}
	})

	t.Run("dirty git repo with untracked file rejected without force", func(t *testing.T) {
		dir := initGitRepo(t)
		if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := EnsureClean(dir, false)
		if !errors.Is(err, ErrDirtyWorktree) {
			t.Fatalf("expected ErrDirtyWorktree, got %v", err)
		}
	})

	t.Run("dirty git repo with modified tracked file rejected without force", func(t *testing.T) {
		dir := initGitRepo(t)
		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("changed"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := EnsureClean(dir, false)
		if !errors.Is(err, ErrDirtyWorktree) {
			t.Fatalf("expected ErrDirtyWorktree, got %v", err)
		}
	})

	t.Run("dirty git repo allowed with force", func(t *testing.T) {
		dir := initGitRepo(t)
		if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := EnsureClean(dir, true); err != nil {
			t.Fatalf("expected nil with force on dirty repo, got %v", err)
		}
	})
}

func initGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test User")

	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "init")

	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}
