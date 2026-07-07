package cmd

import (
	"github.com/spf13/cobra"
	"github.com/submit-automation/cli/internal/doctor"
)

func init() {
	rootCmd.AddCommand(doctorCmd)
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check Flutter, JDK, and platform toolchain",
	Run: func(cmd *cobra.Command, args []string) {
		checks := doctor.Run(".")
		doctor.Print(checks)
	},
}
