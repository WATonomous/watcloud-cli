package usage

import (
	"errors"
	"testing"
	"time"
)

func TestRecordSendsCommand(t *testing.T) {
	var got string
	record("slurm run", func(msg string) error {
		got = msg
		return errors.New("no syslog here")
	})
	if want := `command="slurm run"`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRecordGivesUpOnAStuckLogger(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	start := time.Now()
	record("du", func(string) error {
		<-release
		return nil
	})
	if elapsed := time.Since(start); elapsed > 10*timeout {
		t.Errorf("a stuck logger held up the command for %v", elapsed)
	}
}
