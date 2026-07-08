package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/submit-automation/cli/internal/config"
	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ui"
)

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configSetCmd)
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage local CLI configuration (tokens, AI key)",
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a config value (codemagic-token, codemagic-app-id, codemagic-workflow, ai-api-key, play-service-account, ...)",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadGlobal()
		if err != nil {
			exitErr(err)
		}
		key, value := args[0], args[1]
		switch key {
		case "codemagic-token":
			cfg.CodemagicToken = value
		case "codemagic-app-id", "codemagic-workflow":
			proj, err := flutter.FindProject(".")
			if err != nil {
				exitErr(fmt.Errorf("%s is per-project — run inside a Flutter project or use automation ios-init", key))
			}
			projCfg, err := config.LoadProject(proj.Root)
			if err != nil {
				exitErr(err)
			}
			if key == "codemagic-app-id" {
				projCfg.CodemagicAppID = value
			} else {
				projCfg.CodemagicWorkflowID = value
			}
			if err := config.SaveProject(proj.Root, projCfg); err != nil {
				exitErr(err)
			}
			ui.PrintOK("Saved " + key + " to .automation/config.json")
			return
		case "ai-api-key":
			cfg.AIAPIKey = value
		case "ai-model":
			cfg.AIModel = value
		case "ai-base-url":
			cfg.AIBaseURL = value
		case "play-service-account":
			cfg.PlayServiceAccount = value
		default:
			exitErr(fmt.Errorf("unknown key %q — use: codemagic-token, codemagic-app-id, codemagic-workflow, ai-api-key, ai-model, ai-base-url, play-service-account", key))
		}
		if err := config.SaveGlobal(cfg); err != nil {
			exitErr(err)
		}
		ui.PrintOK("Saved " + key)
	},
}
