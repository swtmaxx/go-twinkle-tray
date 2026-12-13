package udp

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

type Handler func(cmd string, arg int) string

func ListenAndServe(port int, remote bool, key string, handler Handler) (*net.UDPConn, error) {
	trimmedKey := strings.TrimSpace(key)
	if strings.ContainsAny(trimmedKey, " \t\r\n") {
		return nil, errors.New("UDP access key cannot contain whitespace")
	}
	if remote && trimmedKey == "" {
		return nil, errors.New("remote UDP requires a non-empty access key")
	}

	host := "127.0.0.1"
	if remote {
		host = "0.0.0.0"
	}
	addr := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.ListenPacket("udp", addr)
	if err != nil {
		return nil, err
	}
	uc := conn.(*net.UDPConn)
	go func() {
		buf := make([]byte, 2048)
		for {
			n, peer, err := uc.ReadFromUDP(buf)
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}
				continue
			}
			fields := strings.Fields(string(buf[:n]))
			if len(fields) == 0 {
				continue
			}
			if trimmedKey != "" {
				if subtle.ConstantTimeCompare([]byte(fields[0]), []byte(trimmedKey)) != 1 {
					_, _ = uc.WriteToUDP([]byte("ERR unauthorized\n"), peer)
					continue
				}
				fields = fields[1:]
				if len(fields) == 0 {
					continue
				}
			}
			cmd := strings.ToLower(fields[0])
			arg := 0
			if cmd == "set" || cmd == "delta" {
				if len(fields) < 2 {
					_, _ = uc.WriteToUDP([]byte("ERR missing argument\n"), peer)
					continue
				}
				parsed, pErr := strconv.Atoi(fields[1])
				if pErr != nil {
					_, _ = uc.WriteToUDP([]byte("ERR invalid argument\n"), peer)
					continue
				}
				arg = parsed
			} else if len(fields) > 1 {
				arg, _ = strconv.Atoi(fields[1])
			}
			reply := handler(cmd, arg)
			if reply != "" {
				_, _ = uc.WriteToUDP([]byte(reply+"\n"), peer)
			}
		}
	}()
	return uc, nil
}
