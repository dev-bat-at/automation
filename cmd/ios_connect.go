package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/submit-automation/cli/internal/config"
	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ios"
	"github.com/submit-automation/cli/internal/ui"
)

var iosConnectCmd = &cobra.Command{
	Use:     "ios-connect",
	Aliases: []string{"iosconnect"},
	Short:   "Connect internal/private Git repo to Codemagic",
	Long: `Link a self-hosted or internal Git repository to Codemagic.

Recommended first time: automation ios-connect --guide
Then configure workflow + .p8 on codemagic.io UI.

API connect (SSH):
  automation ios-connect --repo git@git.company.com:team/hi_car.git --ssh-key C:\Users\you\.ssh\codemagic_rsa`,
	Run: func(cmd *cobra.Command, args []string) {
		guide, _ := cmd.Flags().GetBool("guide")
		if guide {
			ios.PrintInternalGitGuide()
			return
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
			ui.PrintStep("Codemagic → User settings → Integrations → Codemagic API")
			token = ui.AskSecret("Codemagic API token")
		}

		repo, _ := cmd.Flags().GetString("repo")
		if repo == "" {
			repo = ui.Ask("Internal Git repo URL (SSH)")
		}
		sshKey, _ := cmd.Flags().GetString("ssh-key")
		if sshKey == "" {
			ui.PrintWarn("No --ssh-key — showing UI guide instead")
			ios.PrintInternalGitGuide()
			exitErr(fmt.Errorf("for private Git, use --ssh-key or follow UI guide above"))
		}

		passphrase, _ := cmd.Flags().GetString("ssh-passphrase")
		if passphrase == "" {
			passphrase = ui.AskSecret("SSH key passphrase (Enter if none)")
		}
		teamID, _ := cmd.Flags().GetString("team-id")

		ui.PrintStep("Connecting repo to Codemagic...")
		ios.PrintSSHPublicKeyHint(sshKey)
		ui.PrintWarn("Ensure the matching .pub key is added as Deploy Key on your internal Git server")

		appID, err := ios.ConnectRepository(ios.ConnectOpts{
			Token:      token,
			RepoURL:    repo,
			SSHKeyPath: sshKey,
			Passphrase: passphrase,
			TeamID:     teamID,
		})
		if err != nil {
			exitErr(err)
		}

		cfg.CodemagicToken = token
		if err := config.SaveGlobal(cfg); err != nil {
			exitErr(err)
		}

		if proj, err := flutter.FindProject("."); err == nil {
			projCfg, err := config.LoadProject(proj.Root)
			if err != nil {
				exitErr(err)
			}
			projCfg.CodemagicAppID = appID
			if err := config.SaveProject(proj.Root, projCfg); err != nil {
				exitErr(err)
			}
		}

		ui.PrintOK(fmt.Sprintf("Connected — Codemagic app ID: %s", appID))
		ui.PrintStep("Next: configure Workflow + .p8 on codemagic.io → automation ios-init")
	},
}

func init() {
	rootCmd.AddCommand(iosConnectCmd)
	iosConnectCmd.Flags().Bool("guide", false, "Show how to connect internal Git via Codemagic UI")
	iosConnectCmd.Flags().String("token", "", "Codemagic API token")
	iosConnectCmd.Flags().String("repo", "", "Git clone URL (SSH or HTTPS)")
	iosConnectCmd.Flags().String("ssh-key", "", "Path to SSH private key for Codemagic")
	iosConnectCmd.Flags().String("ssh-passphrase", "", "SSH key passphrase")
	iosConnectCmd.Flags().String("team-id", "", "Codemagic team ID (optional)")
}
