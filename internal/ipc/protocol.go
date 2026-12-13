package ipc

import (
	"errors"
	"strings"
)

var ErrNoServer = errors.New("no running Go Twinkle Tray instance")

type Server interface {
	Stop()
}

// ParseCommand splits a wire command line into an uppercase verb and arguments.
// PROFILE keeps the rest of the line intact so profile names can contain spaces.
func ParseCommand(line string) (cmd string, args []string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return "", nil
	}
	idx := strings.IndexAny(trimmed, " \t\r\n")
	if idx < 0 {
		return strings.ToUpper(trimmed), nil
	}
	cmd = strings.ToUpper(trimmed[:idx])
	rest := strings.TrimSpace(trimmed[idx+1:])
	if rest == "" {
		return cmd, nil
	}
	if cmd == "PROFILE" {
		return cmd, []string{rest}
	}
	return cmd, strings.Fields(rest)
}
