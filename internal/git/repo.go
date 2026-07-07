package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type Repo struct {
	Root string
}

func Open(root string) (*Repo, error) {
	if out, err := run(root, "rev-parse", "--git-dir"); err != nil || strings.TrimSpace(out) == "" {
		return nil, fmt.Errorf("not a git repository")
	}
	return &Repo{Root: root}, nil
}

func run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		if buf.Len() > 0 {
			return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(buf.String()))
		}
		return "", err
	}
	return strings.TrimSpace(buf.String()), nil
}

func (r *Repo) CurrentBranch() (string, error) {
	return run(r.Root, "branch", "--show-current")
}

func (r *Repo) HasUncommitted() (bool, error) {
	out, err := run(r.Root, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

func (r *Repo) UnpushedCount() (int, error) {
	branch, err := r.CurrentBranch()
	if err != nil || branch == "" {
		return 0, err
	}
	upstream, err := run(r.Root, "rev-parse", "--abbrev-ref", branch+"@{upstream}")
	if err != nil {
		return 0, nil // no upstream
	}
	_ = upstream
	out, err := run(r.Root, "rev-list", "--count", branch+"@{upstream}.."+branch)
	if err != nil {
		return 0, nil
	}
	var n int
	fmt.Sscanf(out, "%d", &n)
	return n, nil
}

func (r *Repo) UpstreamBranch() (string, error) {
	branch, err := r.CurrentBranch()
	if err != nil {
		return "", err
	}
	return run(r.Root, "rev-parse", "--abbrev-ref", branch+"@{upstream}")
}

func (r *Repo) RemotePubspecVersion() (string, error) {
	branch, err := r.CurrentBranch()
	if err != nil {
		return "", err
	}
	upstream, err := run(r.Root, "rev-parse", "--abbrev-ref", branch+"@{upstream}")
	if err != nil {
		upstream, err = run(r.Root, "symbolic-ref", "refs/remotes/origin/HEAD")
		if err != nil {
			upstream = "origin/main"
		} else {
			upstream = strings.TrimPrefix(upstream, "refs/remotes/")
		}
	}
	content, err := run(r.Root, "show", upstream+":pubspec.yaml")
	if err != nil {
		return "", err
	}
	return parseVersion(content), nil
}

func parseVersion(yaml string) string {
	for _, line := range strings.Split(yaml, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "version:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "version:"))
		}
	}
	return ""
}

func (r *Repo) DiffStat() (string, error) {
	return run(r.Root, "diff", "--stat", "HEAD")
}

func (r *Repo) DiffStatCached() (string, error) {
	out, err := run(r.Root, "diff", "--cached", "--stat")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) != "" {
		return out, nil
	}
	return r.DiffStat()
}

func (r *Repo) ChangedFiles() (string, error) {
	return run(r.Root, "status", "--porcelain")
}

func (r *Repo) CheckoutNewBranch(name string) error {
	_, err := run(r.Root, "checkout", "-b", name)
	return err
}

func (r *Repo) CheckoutBranch(name string) error {
	_, err := run(r.Root, "checkout", name)
	return err
}

func (r *Repo) AddAll() error {
	_, err := run(r.Root, "add", "-A")
	return err
}

func (r *Repo) Commit(message string) error {
	_, err := run(r.Root, "commit", "-m", message)
	return err
}

func (r *Repo) Push(branch string, setUpstream bool) error {
	args := []string{"push"}
	if setUpstream {
		args = append(args, "-u", "origin", branch)
	} else {
		args = append(args, "origin", branch)
	}
	_, err := run(r.Root, args...)
	return err
}

func (r *Repo) BranchExists(name string) bool {
	_, err := run(r.Root, "rev-parse", "--verify", name)
	return err == nil
}
