package cmd

import (
	"os"
	"strings"

	"watcloud-cli/internal/usage"

	"github.com/spf13/cobra"
)

// Tests replace this so they don't log.
var recordUsage = usage.Record

var rootCmd = &cobra.Command{
	Use:   "watcloud",
	Short: "WATcloud CLI: Inspect resource usage",
	Long:  `WATcloud CLI is a tool to monitor WATcloud resource usage.`,
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
	// Before the command rather than after, since slurm run execs srun. A
	// subcommand with its own PersistentPreRun would skip this.
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if name := usageName(cmd); name != "" {
			recordUsage(name)
		}
	},
}

// usageName returns the command without "watcloud", or "" for cobra's own
// help and completion commands. Aliases count as the command they stand for.
func usageName(cmd *cobra.Command) string {
	name := strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ")
	if name == "help" || strings.HasPrefix(name, "__") {
		return ""
	}
	return name
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
