package main

import (
	"fmt"
	"net"
	"sync"
)

type Server struct {
	ln       net.Listener
	clients  map[net.Conn]bool
	mu       sync.Mutex
	wg       sync.WaitGroup
	shutdown chan struct{}
	connChan chan struct{}
}

func createServer(addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	return ln, nil
}

func shutdownServer(server *Server) error {
	server.ln.Close()
	server.wg.Wait()
	return nil
}

func (s *Server) handleConnection(conn net.Conn) {
	s.wg.Add(1)
	defer s.wg.Done()
	return
}

func main() {
	ln, err := createServer(":8080")

	if err != nil {
		fmt.Println("Error creating server:", err)
		return
	}

	server := &Server{
		ln:       ln,
		clients:  make(map[net.Conn]bool),
		shutdown: make(chan struct{}),
		connChan: make(chan struct{}),
	}

	defer shutdownServer(server)

	for {
		select {
		case <-server.shutdown:
			server.wg.Wait()
			for conn := range server.clients {
				conn.Close()
				server.mu.Lock()
				delete(server.clients, conn)
				server.mu.Unlock()
			}

			server.ln.Close()
			return

		case <-server.connChan:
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
}
