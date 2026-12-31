//go:build unix

package usage

import (
	"context"
	"os/exec"
)

// journald stores the sender's command line, so logger sends the message to
// keep our arguments out of the journal.
func send(msg string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/logger", "-t", Tag, "-p", "user.info", "--", msg).Run()
}
