package git

import (
	"fmt"

	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ui"
)

type PreflightResult struct {
	Warnings []string
	Blocked  []string
}

type PreflightOpts struct {
	ProjectRoot string
	Platform    string // android | ios
}

func Preflight(opts PreflightOpts) (*PreflightResult, error) {
	res := &PreflightResult{}

	repo, err := Open(opts.ProjectRoot)
	if err != nil {
		res.Warnings = append(res.Warnings, "Not a git repository — Codemagic iOS builds require pushed Git code")
		return res, nil
	}

	uncommitted, err := repo.HasUncommitted()
	if err != nil {
		return nil, err
	}
	if uncommitted {
		res.Warnings = append(res.Warnings, "Uncommitted changes — build may not match Git. Use --git-auto to commit & push first")
	}

	unpushed, err := repo.UnpushedCount()
	if err != nil {
		return nil, err
	}
	if unpushed > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%d unpushed commit(s) on current branch — push before iOS cloud build", unpushed))
	}

	localVer, err := flutter.PubspecVersion(opts.ProjectRoot)
	if err != nil {
		return nil, err
	}
	if localVer == "" {
		res.Warnings = append(res.Warnings, "No version: line found in pubspec.yaml")
	} else {
		remoteVer, err := repo.RemotePubspecVersion()
		if err == nil && remoteVer != "" && remoteVer == localVer {
			res.Warnings = append(res.Warnings,
				fmt.Sprintf("pubspec version unchanged (%s) vs remote — Play Store / App Store may reject duplicate build number", localVer))
		}
	}

	if opts.Platform == "ios" && uncommitted {
		res.Blocked = append(res.Blocked, "iOS deploy needs committed code on Git — commit & push or use --git-auto")
	}
	if opts.Platform == "ios" && unpushed > 0 && !uncommitted {
		res.Warnings = append(res.Warnings, "iOS Codemagic builds from remote Git — unpushed commits will NOT be included")
	}

	return res, nil
}

func PrintPreflight(res *PreflightResult) {
	for _, w := range res.Warnings {
		ui.PrintWarn(w)
	}
	for _, b := range res.Blocked {
		fmt.Println("✗", b)
	}
}

func ConfirmAfterPreflight(res *PreflightResult, gitAuto bool) bool {
	if len(res.Blocked) > 0 && !gitAuto {
		return false
	}
	if len(res.Warnings) == 0 {
		return true
	}
	if gitAuto {
		return true
	}
	return ui.Confirm("Warnings above — continue anyway?")
}
