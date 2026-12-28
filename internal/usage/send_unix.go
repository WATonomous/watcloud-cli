//go:build unix

package usage

import "log/syslog"

func send(msg string) error {
	w, err := syslog.New(syslog.LOG_INFO|syslog.LOG_USER, Tag)
	if err != nil {
		return err
	}
	defer w.Close()
	return w.Info(msg)
}
