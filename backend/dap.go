package main

import (
	"log"
	"net/http"

	"github.com/coder/websocket"
)

type DapServer struct {
	serveMux http.ServeMux
}

func NewDapServer() *DapServer {
	return &DapServer{}
}

func (s *DapServer) WSHandle(w http.ResponseWriter, r *http.Request) {
	log.Printf("Connection received")
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		log.Fatalf("Failed to upgrade connection to ws: %v", err)
		return
	}

	conn := NewConn(ws)
	_ = conn
}

func (s *DapServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.serveMux.ServeHTTP(w, r)
}
