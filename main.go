package main

import (
	"os"

	"github.com/submit-automation/cli/cmd"
)

func main() {
	normalizeHelpFlags(os.Args)
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// normalizeHelpFlags accepts --h as shorthand for --help (common typo/habit).
func normalizeHelpFlags(args []string) {
	for i, a := range args {
		if a == "--h" {
			args[i] = "--help"
		}
	}
}
