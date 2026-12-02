package main

import (
	"net"
	"sync"
)

type Server struct {
	ln      net.Listener
	clients map[net.Conn]bool
	mu      sync.Mutex
}

func createServer(addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	return ln, nil
}

func shutdownServer(ln net.Listener) error {

}
