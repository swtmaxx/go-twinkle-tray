package ipc

import "testing"

func TestParseCommand(t *testing.T) {
	cmd, args := ParseCommand("  list \n")
	if cmd != "LIST" || len(args) != 0 {
		t.Fatalf("unexpected LIST parse: %q %v", cmd, args)
	}
	cmd, args = ParseCommand("set 0 75")
	if cmd != "SET" || len(args) != 2 || args[0] != "0" || args[1] != "75" {
		t.Fatalf("unexpected SET parse: %q %v", cmd, args)
	}
	cmd, args = ParseCommand("profile Night Reading")
	if cmd != "PROFILE" || len(args) != 1 || args[0] != "Night Reading" {
		t.Fatalf("unexpected PROFILE parse: %q %v", cmd, args)
	}
}
