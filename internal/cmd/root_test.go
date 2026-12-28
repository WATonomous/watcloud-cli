package cmd

import (
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestUsageRecordsOnlyTheCommandName(t *testing.T) {
	tests := []struct {
		args string
		want string
	}{
		{"du", "du"},
		{"quota list", "quota list"},
		{"docker start", "docker start"},
		{"docker run", "docker start"},
		{"slurm run --batch --time 1h -- python secret.py", "slurm run"},
		{"slurm subscribe 123 --discord=https://example.com/secret", "slurm subscribe"},
		{"slurm subscribe 123 someone@example.com", "slurm subscribe"},

		// Nothing was run.
		{"", ""},
		{"quota", ""},
		{"help quota", ""},
		{"quota list --help", ""},
		{"slurm subscribe 1 2 3", ""},
		{"nonsense", ""},
		{"__complete quota", ""},
	}

	stubCommands(t, rootCmd)
	var got []string
	original := recordUsage
	recordUsage = func(command string) { got = append(got, command) }
	t.Cleanup(func() { recordUsage = original })
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })

	for _, tt := range tests {
		got = nil
		rootCmd.SetArgs(strings.Fields(tt.args))
		_ = rootCmd.Execute()
		if joined := strings.Join(got, ","); joined != tt.want {
			t.Errorf("watcloud %s: recorded %q, want %q", tt.args, joined, tt.want)
		}
	}
}

// Every command must reach the root's hook, including ones added later.
func TestNoCommandSkipsUsage(t *testing.T) {
	var check func(*cobra.Command)
	check = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			if sub.PersistentPreRun != nil || sub.PersistentPreRunE != nil {
				t.Errorf("%s has its own PersistentPreRun, so its runs aren't counted", sub.CommandPath())
			}
			check(sub)
		}
	}
	check(rootCmd)
}

// stubCommands makes every runnable command do nothing until the test ends.
func stubCommands(t *testing.T, parent *cobra.Command) {
	for _, c := range parent.Commands() {
		if c.Runnable() {
			run, runE := c.Run, c.RunE
			c.Run, c.RunE = func(*cobra.Command, []string) {}, nil
			t.Cleanup(func() { c.Run, c.RunE = run, runE })
		}
		stubCommands(t, c)
	}
}
