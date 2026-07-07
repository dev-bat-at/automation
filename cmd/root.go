package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/submit-automation/cli/internal/flutter"
)

var noFVM bool

var rootCmd = &cobra.Command{
	Use:   "automation",
	Short: "Build and deploy Flutter apps (Android & iOS)",
	Long: `automation — Flutter build & deploy from the terminal.

  automation --version       Show version
  automation doctor          Check Flutter, JDK, FVM, git toolchain
  automation init            Android signing key (android/app + key.properties)
  automation build           Build release App Bundle (.aab)
  automation deploy          Upload to Play Store closed testing
  automation release         Git check → build → deploy (Android, one shot)
  automation ios-connect     Connect internal Git repo to Codemagic
  automation ios-init        Link Codemagic UI workflow (no yaml)
  automation ios-deploy      Trigger Codemagic UI build → TestFlight
  automation ios-release     Git check → push → Codemagic → TestFlight
  automation config set      Save tokens / API keys locally

Flags: --git-auto  --git-ai  --branch  --no-fvm

Secrets stay on your machine only.`,
	Version: Version,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&noFVM, "no-fvm", false, "Use global flutter instead of fvm")
	cobra.OnInitialize(func() {
		flutter.PreferGlobalFlutter = noFVM
	})
}

func Execute() error {
	return rootCmd.Execute()
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "Error:", err)
	os.Exit(1)
}
