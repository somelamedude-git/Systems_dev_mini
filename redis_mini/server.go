package main

import (
	"fmt"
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
	return ln.Close()
}

func (s *Server) handleConnection(conn net.Conn) {
	return
}

func main() {
	ln, err := createServer(":8080")
	if err != nil {
		fmt.Println("Error creating server:", err)
		return
	}
	defer shutdownServer(ln)

	server := &Server{
		ln:      ln,
		clients: make(map[net.Conn]bool),
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		server.mu.Lock()
		server.clients[conn] = true
		server.mu.Unlock()

		go server.handleConnection(conn)
	}
}
