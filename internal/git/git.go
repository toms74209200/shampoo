package git

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/toms74209200/shampoo/internal/rule"
)

type Repository struct {
	Root      string
	CommonDir string
	GitDir    string
}

func Open(dir string) (Repository, error) {
	var paths []string
	for _, flag := range []string{"--show-toplevel", "--absolute-git-dir", "--git-common-dir"} {
		cmd := exec.Command("git", "rev-parse", "--path-format=absolute", flag)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			return Repository{}, fmt.Errorf("git rev-parse %s: %w", flag, err)
		}
		paths = append(paths, strings.TrimSpace(string(out)))
	}
	return Repository{Root: paths[0], GitDir: paths[1], CommonDir: paths[2]}, nil
}

func (r Repository) Snapshot() (tree string, err error) {
	dir, err := os.MkdirTemp(r.GitDir, "shampoo-index-")
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	index := filepath.Join(dir, "index")
	info, err := os.Stat(filepath.Join(r.GitDir, "index"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err == nil {
		data, err := os.ReadFile(filepath.Join(r.GitDir, "index"))
		if err != nil {
			return "", err
		}
		if err := errors.Join(os.WriteFile(index, data, 0o600), os.Chtimes(index, info.ModTime(), info.ModTime())); err != nil {
			return "", err
		}
	}
	env := append(os.Environ(), "GIT_INDEX_FILE="+index, "GIT_OPTIONAL_LOCKS=0")
	config := []string{"-c", "core.splitIndex=false", "-c", "core.sparseCheckout=true", "-c", "sparse.expectFilesOutsideOfPatterns=false"}
	list := exec.Command("git", append(config, "ls-files", "-z", "--deleted")...)
	list.Dir = r.Root
	list.Env = env
	var reason bytes.Buffer
	list.Stderr = &reason
	deleted, err := list.Output()
	if err != nil {
		return "", fmt.Errorf("git ls-files: %w: %s", err, &reason)
	}
	refresh := exec.Command("git", append(config, "update-index", "-q", "--unmerged", "--really-refresh", "--force-remove", "-z", "--stdin")...)
	refresh.Dir = r.Root
	refresh.Env = env
	refresh.Stdin = bytes.NewReader(deleted)
	if out, err := refresh.CombinedOutput(); err != nil {
		return "", fmt.Errorf("git update-index: %w: %s", err, out)
	}
	add := exec.Command("git", append(config, "add", "--all", "--sparse")...)
	add.Dir = r.Root
	add.Env = env
	if out, err := add.CombinedOutput(); err != nil {
		return "", fmt.Errorf("git add: %w: %s", err, out)
	}
	write := exec.Command("git", append(config, "write-tree")...)
	write.Dir = r.Root
	write.Env = env
	out, err := write.Output()
	if err != nil {
		return "", fmt.Errorf("git write-tree: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (r Repository) Passed(transition rule.Transition) (string, error) {
	recorded := exec.Command("git", "rev-parse", "--quiet", "--verify", "refs/worktree/shampoo/"+string(transition))
	recorded.Dir = r.Root
	if out, err := recorded.Output(); err == nil {
		return strings.TrimSpace(string(out)), nil
	} else if exit := (*exec.ExitError)(nil); !errors.As(err, &exit) {
		return "", fmt.Errorf("git rev-parse: %w", err)
	}
	head := exec.Command("git", "rev-parse", "--verify", "HEAD^{tree}")
	head.Dir = r.Root
	out, err := head.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse HEAD: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (r Repository) Changed(from, to string) ([]string, error) {
	cmd := exec.Command("git", "diff", "--name-only", "-z", "--no-renames", from, to)
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff: %w", err)
	}
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }), nil
}

func (r Repository) Record(transition rule.Transition, tree string) error {
	cmd := exec.Command("git", "update-ref", "refs/worktree/shampoo/"+string(transition), tree)
	cmd.Dir = r.Root
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git update-ref: %w: %s", err, out)
	}
	return nil
}

func (r Repository) Head() (string, error) {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse HEAD: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (r Repository) Branch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse --abbrev-ref: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (r Repository) Reflog(branch string) ([]byte, error) {
	cmd := exec.Command("git", "log", "--walk-reflogs", "--ignore-missing", "--date=unix", "--format=%gd%x09%gs", "refs/heads/"+branch, "--")
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log --walk-reflogs: %w", err)
	}
	return out, nil
}

func (r Repository) Unmerged() ([]string, error) {
	cmd := exec.Command("git", "branch", "--no-merged", "HEAD", "--format=%(refname:short)")
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git branch --no-merged: %w", err)
	}
	return strings.Fields(string(out)), nil
}

func (r Repository) Branches() ([]string, error) {
	cmd := exec.Command("git", "branch", "--format=%(refname:short)")
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git branch: %w", err)
	}
	return strings.Fields(string(out)), nil
}

func (r Repository) DefaultBranch() (string, error) {
	for _, ref := range []string{"refs/remotes/origin/HEAD", "refs/heads/main", "refs/heads/master"} {
		cmd := exec.Command("git", "rev-parse", "--quiet", "--verify", "--symbolic-full-name", ref)
		cmd.Dir = r.Root
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(out))
		name = strings.TrimPrefix(strings.TrimPrefix(name, "refs/remotes/origin/"), "refs/heads/")
		return name, nil
	}
	return "", errors.New("git: no default branch among origin/HEAD, main and master")
}

func (r Repository) Base() (string, error) {
	branch, err := r.DefaultBranch()
	if err != nil {
		return "", err
	}
	cmd := exec.Command("git", "merge-base", "HEAD", branch)
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git merge-base %s: %w", branch, err)
	}
	tree := exec.Command("git", "rev-parse", strings.TrimSpace(string(out))+"^{tree}")
	tree.Dir = r.Root
	out, err = tree.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

type Diff struct {
	Added   int
	Removed int
}

func (r Repository) Diff(from, to string) (Diff, error) {
	cmd := exec.Command("git", "diff", "--numstat", "--no-renames", from, to)
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return Diff{}, fmt.Errorf("git diff --numstat: %w", err)
	}
	var diff Diff
	for _, row := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		var added, removed int
		if _, err := fmt.Sscanf(row, "%d\t%d", &added, &removed); err == nil {
			diff.Added += added
			diff.Removed += removed
		}
	}
	return diff, nil
}

func (r Repository) Patch(from, to string) ([]byte, error) {
	cmd := exec.Command("git", "diff", "--unified=0", "--no-renames", "--no-color", from, to)
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff --unified=0: %w", err)
	}
	return out, nil
}

func (r Repository) Commits() ([]string, error) {
	branch, err := r.DefaultBranch()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("git", "rev-list", "HEAD", "^"+branch)
	cmd.Dir = r.Root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git rev-list HEAD ^%s: %w", branch, err)
	}
	return strings.Fields(string(out)), nil
}
