package main

import (
	"encoding/json"
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/google/go-dap"
	godap "github.com/google/go-dap"
)

type SessionState struct {
	Initialized bool
	BreakpointsSet bool
	Configured bool
	Running bool
	Paused bool
}

type DapServer struct {
	serveMux http.ServeMux
	cmd *exec.Cmd

	stdin io.WriteCloser
	mu sync.RWMutex

	seq int

	pending map[int]dap.Message
	sessionState SessionState
}

func NewDapServer() *DapServer {
	return &DapServer{
		pending: make(map[int]godap.Message),
	}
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

func (s *DapServer) StartDap() error  {
	cmd := exec.Command("gdb", "-i=dap")
	var err error
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return errors.New(fmt.Sprintf("Failed to start dap: %v", err)) 
	}

	s.cmd = cmd
	s.stdin = stdin

	go s.readLoop(stdout)
	go io.Copy(os.Stderr, stderr)
	log.Printf("Started dap\n");

	return nil
}

func (server *DapServer) readLoop(stdout io.Reader) {
}
