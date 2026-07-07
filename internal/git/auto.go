package git

import (
	"fmt"
	"strings"
	"time"

	"github.com/submit-automation/cli/internal/config"
	"github.com/submit-automation/cli/internal/ui"
)

type AutoOpts struct {
	Repo     *Repo
	Platform string // android | ios
	Branch   string
	UseAI    bool
}

type AutoResult struct {
	Branch  string
	Commit  string
	Pushed  bool
}

func AutoCommitPush(opts AutoOpts) (*AutoResult, error) {
	cfg, _ := config.LoadGlobal()

	uncommitted, err := opts.Repo.HasUncommitted()
	if err != nil {
		return nil, err
	}
	unpushed, err := opts.Repo.UnpushedCount()
	if err != nil {
		return nil, err
	}

	if !uncommitted && unpushed == 0 && opts.Branch == "" {
		branch, _ := opts.Repo.CurrentBranch()
		ui.PrintOK("Git clean and pushed — nothing to commit")
		return &AutoResult{Branch: branch, Pushed: true}, nil
	}

	branch := opts.Branch
	commitMsg := ""

	if opts.UseAI && cfg.AIAPIKey != "" {
		branch, commitMsg, err = GenerateWithAI(cfg, opts.Repo, opts.Platform)
		if err != nil {
			ui.PrintWarn("AI generation failed, using fallback: " + err.Error())
			branch, commitMsg = "", ""
		}
	} else if opts.UseAI && cfg.AIAPIKey == "" {
		ui.PrintWarn("--git-ai set but no AI API key — run: automation config set ai-api-key <key>")
	}

	if branch == "" {
		branch = defaultBranch(opts.Platform)
	}
	if commitMsg == "" {
		commitMsg, err = GenerateHeuristic(opts.Repo, opts.Platform)
		if err != nil {
			return nil, err
		}
	}

	if opts.Branch == "" && !opts.UseAI {
		asked := ui.Ask(fmt.Sprintf("Branch name [%s]", branch))
		if asked != "" {
			branch = asked
		}
	}

	ui.PrintStep(fmt.Sprintf("Git auto: branch %s", branch))

	current, _ := opts.Repo.CurrentBranch()
	if current != branch {
		if opts.Repo.BranchExists(branch) {
			if err := opts.Repo.CheckoutBranch(branch); err != nil {
				return nil, err
			}
		} else if err := opts.Repo.CheckoutNewBranch(branch); err != nil {
			return nil, err
		}
	}

	if uncommitted {
		if err := opts.Repo.AddAll(); err != nil {
			return nil, err
		}
		ui.PrintStep(fmt.Sprintf("Commit: %s", commitMsg))
		if err := opts.Repo.Commit(commitMsg); err != nil {
			return nil, err
		}
	}

	ui.PrintStep("Pushing to origin...")
	if err := opts.Repo.Push(branch, true); err != nil {
		return nil, fmt.Errorf("git push: %w", err)
	}

	ui.PrintOK(fmt.Sprintf("Pushed %s", branch))
	return &AutoResult{Branch: branch, Commit: commitMsg, Pushed: true}, nil
}

func defaultBranch(platform string) string {
	ts := time.Now().Format("2006-01-02-1504")
	return fmt.Sprintf("release/%s-%s", platform, ts)
}

func GenerateHeuristic(repo *Repo, platform string) (string, error) {
	files, err := repo.ChangedFiles()
	if err != nil {
		return "", err
	}
	stat, _ := repo.DiffStatCached()

	scope := "app"
	var areas []string
	for _, line := range strings.Split(files, "\n") {
		line = strings.TrimSpace(line)
		if len(line) < 4 {
			continue
		}
		path := strings.TrimSpace(line[3:])
		switch {
		case strings.HasPrefix(path, "lib/"):
			areas = append(areas, "lib")
		case strings.HasPrefix(path, "android/"):
			areas = append(areas, "android")
		case strings.HasPrefix(path, "ios/"):
			areas = append(areas, "ios")
		case path == "pubspec.yaml":
			areas = append(areas, "deps")
		}
	}
	areas = unique(areas)
	if len(areas) > 0 {
		scope = strings.Join(areas, ",")
	}

	summary := strings.TrimSpace(stat)
	if summary == "" {
		summary = "updated sources"
	} else if len(summary) > 80 {
		summary = summary[:77] + "..."
	}

	return fmt.Sprintf("chore(%s): pre-%s build — %s", scope, platform, summary), nil
}

func unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
