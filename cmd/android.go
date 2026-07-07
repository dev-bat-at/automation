package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/submit-automation/cli/internal/android"
	"github.com/submit-automation/cli/internal/config"
	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ui"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create Android upload keystore (android/app) and key.properties",
	Run: func(cmd *cobra.Command, args []string) {
		proj, err := flutter.FindProject(".")
		if err != nil {
			exitErr(err)
		}
		force, _ := cmd.Flags().GetBool("force")
		if err := android.InitSigning(proj, force); err != nil {
			exitErr(err)
		}
	},
}

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build Android release App Bundle (.aab)",
	Run: func(cmd *cobra.Command, args []string) {
		proj, err := flutter.FindProject(".")
		if err != nil {
			exitErr(err)
		}
		if _, err := runGitWorkflow(proj, "android"); err != nil {
			exitErr(err)
		}
		if err := android.BuildAppBundle(proj); err != nil {
			exitErr(err)
		}
		aab, _ := android.FindAAB(proj)
		ui.PrintOK("Built: " + aab)
	},
}

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Upload AAB to Play Store closed testing",
	Run: func(cmd *cobra.Command, args []string) {
		proj, err := flutter.FindProject(".")
		if err != nil {
			exitErr(err)
		}
		if _, err := runGitWorkflow(proj, "android"); err != nil {
			exitErr(err)
		}
		runAndroidDeploy(cmd, proj)
	},
}

var releaseCmd = &cobra.Command{
	Use:   "release",
	Short: "Git check → build → deploy to Play Store",
	Run: func(cmd *cobra.Command, args []string) {
		proj, err := flutter.FindProject(".")
		if err != nil {
			exitErr(err)
		}
		if _, err := runGitWorkflow(proj, "android"); err != nil {
			exitErr(err)
		}
		if err := android.BuildAppBundle(proj); err != nil {
			exitErr(err)
		}
		aab, _ := android.FindAAB(proj)
		ui.PrintOK("Built: " + aab)
		runAndroidDeploy(cmd, proj)
	},
}

func runAndroidDeploy(cmd *cobra.Command, proj *flutter.Project) {
	cfg, err := config.LoadGlobal()
	if err != nil {
		exitErr(err)
	}

	saPath, _ := cmd.Flags().GetString("service-account")
	if saPath == "" {
		saPath = cfg.PlayServiceAccount
	}
	if saPath == "" {
		saPath = ui.Ask("Path to Google Play service account JSON")
	}
	if saPath == "" {
		exitErr(os.ErrInvalid)
	}

	if cfg.PlayServiceAccount != saPath {
		cfg.PlayServiceAccount = saPath
		_ = config.SaveGlobal(cfg)
	}

	track, _ := cmd.Flags().GetString("track")
	if err := android.Deploy(context.Background(), proj, saPath, track); err != nil {
		exitErr(err)
	}
}

func init() {
	rootCmd.AddCommand(initCmd, buildCmd, deployCmd, releaseCmd)

	initCmd.Flags().Bool("force", false, "Recreate signing even if key exists")

	for _, c := range []*cobra.Command{deployCmd, releaseCmd} {
		c.Flags().String("service-account", "", "Google Play service account JSON path")
		c.Flags().String("track", "alpha", "Play Store track (internal, alpha, beta, production)")
	}

	bindGitFlags(buildCmd)
	bindGitFlags(deployCmd)
	bindGitFlags(releaseCmd)
}
