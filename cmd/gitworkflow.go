package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/git"
	"github.com/submit-automation/cli/internal/ui"
)

var (
	gitAuto  bool
	gitAI    bool
	gitBranch string
)

func bindGitFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&gitAuto, "git-auto", false, "Auto commit, create branch, and push before build/deploy")
	cmd.Flags().BoolVar(&gitAI, "git-ai", false, "Use AI to generate commit message and branch (requires ai-api-key in config)")
	cmd.Flags().StringVar(&gitBranch, "branch", "", "Git branch for push and Codemagic build")
}

func runGitWorkflow(proj *flutter.Project, platform string) (branch string, err error) {
	pf, err := git.Preflight(git.PreflightOpts{
		ProjectRoot: proj.Root,
		Platform:    platform,
	})
	if err != nil {
		return "", err
	}
	git.PrintPreflight(pf)

	if len(pf.Blocked) > 0 && !gitAuto {
		return "", fmt.Errorf("blocked by git checks — fix above or use --git-auto")
	}
	if !git.ConfirmAfterPreflight(pf, gitAuto) {
		return "", fmt.Errorf("cancelled")
	}

	branch = gitBranch
	repo, repoErr := git.Open(proj.Root)

	if gitAuto {
		if repoErr != nil {
			return "", fmt.Errorf("--git-auto requires a git repository")
		}
		result, err := git.AutoCommitPush(git.AutoOpts{
			Repo:     repo,
			Platform: platform,
			Branch:   gitBranch,
			UseAI:    gitAI,
		})
		if err != nil {
			return "", err
		}
		branch = result.Branch
	} else if branch == "" && repoErr == nil {
		current, _ := repo.CurrentBranch()
		if platform == "ios" {
			asked := ui.Ask(fmt.Sprintf("Git branch for Codemagic build [%s]", current))
			if asked != "" {
				branch = asked
			} else {
				branch = current
			}
		} else {
			branch = current
		}
	}

	if branch == "" && repoErr == nil {
		branch, _ = repo.CurrentBranch()
	}
	return branch, nil
}
