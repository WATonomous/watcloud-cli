// Package usage logs which command was run, so usage can be counted per node.
package usage

import (
	"fmt"
	"time"
)

// Tag is the syslog identifier that infra-config's usage exporter reads.
const Tag = "watcloud-cli"

// Logging must never hold up the command the user asked for.
const timeout = 200 * time.Millisecond

// Record logs a run of command, e.g. "slurm run". Pass only the command's name:
// arguments can hold paths, email addresses and webhook URLs. Failures are
// ignored.
func Record(command string) {
	record(command, send)
}

func record(command string, send func(string) error) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = send(message(command))
	}()
	select {
	case <-done:
	case <-time.After(timeout):
	}
}

func message(command string) string {
	return fmt.Sprintf("command=%q", command)
}
