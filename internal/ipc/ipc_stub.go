//go:build !windows

package ipc

func StartServer(handler func(req string) string) (Server, error) {
	return noopServer{}, nil
}

type noopServer struct{}

func (noopServer) Stop() {}

func Send(req string) (string, error) {
	return "", ErrNoServer
}
