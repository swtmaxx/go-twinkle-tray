package udp

import (
	"net"
	"testing"
	"time"
)

func TestRemoteRequiresKey(t *testing.T) {
	if conn, err := ListenAndServe(0, true, "", func(string, int) string { return "OK" }); err == nil {
		conn.Close()
		t.Fatal("expected error when remote=true and key is empty")
	}
}

func TestAuthAndCommandDispatch(t *testing.T) {
	conn, err := ListenAndServe(0, false, "s3cr3t", func(cmd string, arg int) string {
		if cmd == "set" && arg == 75 {
			return "OK 75"
		}
		return "ERR"
	})
	if err != nil {
		t.Fatalf("ListenAndServe: %v", err)
	}
	defer conn.Close()

	cli, err := net.Dial("udp", conn.LocalAddr().String())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer cli.Close()

	sendRecv := func(msg string) string {
		_ = cli.SetDeadline(time.Now().Add(time.Second))
		if _, err := cli.Write([]byte(msg)); err != nil {
			t.Fatalf("Write: %v", err)
		}
		buf := make([]byte, 256)
		n, err := cli.Read(buf)
		if err != nil {
			t.Fatalf("Read: %v", err)
		}
		return string(buf[:n])
	}

	if got := sendRecv("wrong set 75"); got != "ERR unauthorized\n" {
		t.Fatalf("expected unauthorized, got %q", got)
	}
	if got := sendRecv("s3cr3tprefix set 75"); got != "ERR unauthorized\n" {
		t.Fatalf("expected prefix attack rejected, got %q", got)
	}
	if got := sendRecv("s3cr3t set 75"); got != "OK 75\n" {
		t.Fatalf("expected OK 75, got %q", got)
	}
}
