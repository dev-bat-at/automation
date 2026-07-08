package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/submit-automation/cli/internal/config"
	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ios"
	"github.com/submit-automation/cli/internal/ui"
)

var iosInitCmd = &cobra.Command{
	Use:     "ios-init",
	Aliases: []string{"iosinit"},
	Short:   "Save Codemagic token and pick UI workflow (no codemagic.yaml)",
	Run: func(cmd *cobra.Command, args []string) {
		proj, err := flutter.FindProject(".")
		if err != nil {
			exitErr(err)
		}

		bundleID, err := proj.BundleID()
		if err != nil {
			bundleID = ui.Ask("iOS Bundle ID (e.g. com.example.app)")
		}

		cfg, err := config.LoadGlobal()
		if err != nil {
			exitErr(err)
		}

		token, _ := cmd.Flags().GetString("token")
		if token == "" {
			token = cfg.CodemagicToken
		}
		if token == "" {
			ui.PrintStep("Codemagic → User settings → Integrations → Codemagic API → Create token")
			token = ui.AskSecret("Codemagic API token")
		}

		withYAML, _ := cmd.Flags().GetBool("with-yaml")
		appID, _ := cmd.Flags().GetString("app-id")
		workflow, _ := cmd.Flags().GetString("workflow")

		saved, err := ios.InitCodemagic(proj, bundleID, ios.InitOpts{
			Token:      token,
			AppID:      appID,
			WorkflowID: workflow,
			WithYAML:   withYAML,
		})
		if err != nil {
			exitErr(err)
		}
		_ = saved
	},
}

var iosDeployCmd = &cobra.Command{
	Use:     "ios-deploy",
	Aliases: []string{"iosdeploy"},
	Short:   "Trigger Codemagic UI workflow → TestFlight",
	Run: func(cmd *cobra.Command, args []string) {
		runIOSDeploy(cmd)
	},
}

var iosReleaseCmd = &cobra.Command{
	Use:     "ios-release",
	Aliases: []string{"iosrelease"},
	Short:   "Git check → push → Codemagic UI build → TestFlight",
	Run: func(cmd *cobra.Command, args []string) {
		runIOSDeploy(cmd)
	},
}

func runIOSDeploy(cmd *cobra.Command) {
	proj, err := flutter.FindProject(".")
	if err != nil {
		exitErr(err)
	}

	branch, err := runGitWorkflow(proj, "ios")
	if err != nil {
		exitErr(err)
	}

	global, err := config.LoadGlobal()
	if err != nil {
		exitErr(err)
	}

	projCfg, err := config.LoadProject(proj.Root)
	if err != nil {
		exitErr(err)
	}

	token, _ := cmd.Flags().GetString("token")
	if token == "" {
		token = global.CodemagicToken
	}
	if token == "" {
		ui.PrintStep("Run: automation ios-init")
		exitErr(fmt.Errorf("Codemagic API token required"))
	}

	appID, _ := cmd.Flags().GetString("app-id")
	if appID == "" {
		appID = projCfg.CodemagicAppID
	}
	if appID == "" && global.CodemagicAppID != "" {
		ui.PrintWarn("Global codemagic-app-id ignored — run automation ios-init in this project folder")
	}
	workflow, _ := cmd.Flags().GetString("workflow")
	if workflow == "" {
		workflow = projCfg.CodemagicWorkflowID
	}
	wait, _ := cmd.Flags().GetBool("wait")

	usedWorkflow, err := ios.DeployCodemagic(proj, token, appID, workflow, branch, wait)
	if err != nil {
		exitErr(err)
	}

	changed := false
	if appID != "" && projCfg.CodemagicAppID != appID {
		projCfg.CodemagicAppID = appID
		changed = true
	}
	if usedWorkflow != "" && projCfg.CodemagicWorkflowID != usedWorkflow {
		projCfg.CodemagicWorkflowID = usedWorkflow
		changed = true
	}
	if changed {
		_ = config.SaveProject(proj.Root, projCfg)
	}
}

func init() {
	rootCmd.AddCommand(iosInitCmd, iosDeployCmd, iosReleaseCmd)

	iosInitCmd.Flags().String("token", "", "Codemagic API token")
	iosInitCmd.Flags().String("app-id", "", "Codemagic application ID")
	iosInitCmd.Flags().String("workflow", "", "Codemagic UI workflow ID")
	iosInitCmd.Flags().Bool("with-yaml", false, "Also generate codemagic.yaml (advanced)")

	for _, c := range []*cobra.Command{iosDeployCmd, iosReleaseCmd} {
		c.Flags().String("token", "", "Codemagic API token")
		c.Flags().String("app-id", "", "Codemagic application ID")
		c.Flags().String("workflow", "", "Codemagic UI workflow ID")
	}
	iosDeployCmd.Flags().Bool("wait", false, "Wait until build finishes")
	iosReleaseCmd.Flags().Bool("wait", true, "Wait until build finishes")

	bindGitFlags(iosDeployCmd)
	bindGitFlags(iosReleaseCmd)
}
