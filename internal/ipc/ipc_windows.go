//go:build windows

package ipc

import (
	"bytes"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const pipeRejectRemoteClients = 0x00000008

var (
	ipcKernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procWaitNamedPipe           = ipcKernel32.NewProc("WaitNamedPipeW")
	procSetNamedPipeHandleState = ipcKernel32.NewProc("SetNamedPipeHandleState")
	procProcessIdToSessionId    = ipcKernel32.NewProc("ProcessIdToSessionId")
)

func getPipeName() string {
	var sid uint32
	_, _, _ = procProcessIdToSessionId.Call(uintptr(os.Getpid()), uintptr(unsafe.Pointer(&sid)))
	return fmt.Sprintf(`\\.\pipe\GoTwinkleTrayIPC_%d`, sid)
}

type winServer struct {
	closed atomic.Bool
	done   chan struct{}
	once   sync.Once
}

func createPipeInstance(pPtr *uint16) (windows.Handle, error) {
	return windows.CreateNamedPipe(
		pPtr,
		windows.PIPE_ACCESS_DUPLEX,
		windows.PIPE_TYPE_MESSAGE|windows.PIPE_READMODE_MESSAGE|windows.PIPE_WAIT|pipeRejectRemoteClients,
		windows.PIPE_UNLIMITED_INSTANCES,
		4096,
		4096,
		0,
		nil,
	)
}

func StartServer(handler func(req string) string) (Server, error) {
	pPtr, err := windows.UTF16PtrFromString(getPipeName())
	if err != nil {
		return nil, err
	}
	firstPipe, err := createPipeInstance(pPtr)
	if err != nil || firstPipe == windows.InvalidHandle {
		return nil, err
	}
	s := &winServer{done: make(chan struct{})}

	go func() {
		defer close(s.done)
		pipe := firstPipe
		for !s.closed.Load() {
			if pipe == windows.InvalidHandle {
				var cErr error
				pipe, cErr = createPipeInstance(pPtr)
				if cErr != nil || pipe == windows.InvalidHandle {
					return
				}
			}

			err := windows.ConnectNamedPipe(pipe, nil)
			if err != nil && err != windows.ERROR_PIPE_CONNECTED {
				_ = windows.CloseHandle(pipe)
				pipe = windows.InvalidHandle
				if s.closed.Load() {
					return
				}
				continue
			}
			if s.closed.Load() {
				_ = windows.DisconnectNamedPipe(pipe)
				_ = windows.CloseHandle(pipe)
				return
			}

			curPipe := pipe
			pipe = windows.InvalidHandle
			go func(p windows.Handle) {
				defer func() {
					_ = windows.DisconnectNamedPipe(p)
					_ = windows.CloseHandle(p)
				}()
				req, ok := readPipeMessage(p, 64*1024)
				if !ok || len(req) == 0 {
					return
				}
				reply := handler(string(req))
				if reply == "" {
					reply = "OK"
				}
				_ = writePipeAll(p, []byte(reply))
				_ = windows.FlushFileBuffers(p)
			}(curPipe)
		}
		if pipe != windows.InvalidHandle {
			_ = windows.CloseHandle(pipe)
		}
	}()

	return s, nil
}

func (s *winServer) Stop() {
	s.once.Do(func() {
		s.closed.Store(true)
		pPtr, err := windows.UTF16PtrFromString(getPipeName())
		if err == nil {
			for i := 0; i < 3; i++ {
				h, err := windows.CreateFile(pPtr, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
				if err == nil {
					_ = windows.CloseHandle(h)
					break
				}
				if err == windows.ERROR_PIPE_BUSY {
					_, _, _ = procWaitNamedPipe.Call(uintptr(unsafe.Pointer(pPtr)), 100)
					continue
				}
				break
			}
		}
		select {
		case <-s.done:
		case <-time.After(500 * time.Millisecond):
		}
	})
}

func Send(req string) (string, error) {
	pPtr, err := windows.UTF16PtrFromString(getPipeName())
	if err != nil {
		return "", err
	}
	var h windows.Handle
	for attempt := 0; attempt < 5; attempt++ {
		h, err = windows.CreateFile(pPtr, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
		if err == nil {
			break
		}
		if err == windows.ERROR_PIPE_BUSY {
			_, _, _ = procWaitNamedPipe.Call(uintptr(unsafe.Pointer(pPtr)), 150)
			continue
		}
		return "", ErrNoServer
	}
	if err != nil {
		return "", ErrNoServer
	}
	defer windows.CloseHandle(h)

	mode := uint32(windows.PIPE_READMODE_MESSAGE)
	_, _, _ = procSetNamedPipeHandleState.Call(uintptr(h), uintptr(unsafe.Pointer(&mode)), 0, 0)

	if err := writePipeAll(h, []byte(req)); err != nil {
		return "", err
	}
	data, ok := readPipeMessage(h, 64*1024)
	if !ok {
		return "", ErrNoServer
	}
	return string(data), nil
}

func writePipeAll(h windows.Handle, data []byte) error {
	for len(data) > 0 {
		var written uint32
		if err := windows.WriteFile(h, data, &written, nil); err != nil {
			return err
		}
		if written == 0 {
			return windows.ERROR_WRITE_FAULT
		}
		data = data[written:]
	}
	return nil
}

func readPipeMessage(h windows.Handle, maxBytes int) ([]byte, bool) {
	var out bytes.Buffer
	chunk := make([]byte, 4096)
	for out.Len() < maxBytes {
		var n uint32
		err := windows.ReadFile(h, chunk, &n, nil)
		if n > 0 {
			out.Write(chunk[:n])
		}
		if err == nil {
			return out.Bytes(), true
		}
		if err == windows.ERROR_MORE_DATA {
			continue
		}
		if out.Len() > 0 {
			return out.Bytes(), true
		}
		return nil, false
	}
	return out.Bytes(), true
}
