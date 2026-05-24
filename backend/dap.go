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

func (s *DapServer) SendWhenReady(builder func(int) dap.Message, ready func(*SessionState) bool) {
	go func() {
		for !ready(&s.sessionState) {
			time.Sleep(time.Second * 1)
		}

		msg := builder(s.seq)
		if err := godap.WriteProtocolMessage(s.stdin, msg); err != nil {
			fmt.Printf("Failed to write message: %v", err)
			return
		}
		s.mu.Lock()
		s.pending[msg.GetSeq()] = msg
		s.mu.Unlock()
		s.seq += 1
		if s_, err := json.MarshalIndent(msg, "", " "); err == nil {
			log.Printf("New pending request: %s", s_)
		}
	}()
}

func (server *DapServer) readLoop(stdout io.Reader) {
	reader := bufio.NewReader(stdout)

	for {
		msg, err := godap.ReadProtocolMessage(reader)
		if err != nil {
			log.Println(err)
			return
		}
		server.mu.Lock()
		server.seq += 1
		server.mu.Unlock()

		switch val := msg.(type) {
		case godap.RequestMessage:
			break
		case *godap.InitializeResponse:
			server.HandleGenericResponse(&val.Response)
			if s, err := json.MarshalIndent(val.Body, "", " "); err == nil {
				log.Printf("InitializeResponse(%2d->%2d): body: %v", val.Seq, val.RequestSeq, string(s))
			}
			break
		case *godap.ConfigurationDoneResponse:
			server.HandleGenericResponse(&val.Response)
			if s, err := json.MarshalIndent(val, "", " "); err == nil {
				log.Printf("ConfigurationDoneResponse(%2d->%2d): body: %v", val.Seq, val.RequestSeq, string(s))
				server.sessionState.Configured = true
			}
			break
		case *godap.SetBreakpointsResponse:
			server.HandleGenericResponse(&val.Response)
			if s, err := json.MarshalIndent(val, "", " "); err == nil {
				log.Printf("SetBreakpointsResponse(%2d->%2d): body: %v", val.Seq, val.RequestSeq, string(s))
				server.sessionState.BreakpointsSet = true
			}
			break
		case *godap.InitializedEvent:
			log.Printf("InitializedEvent(%2d): %v", val.Seq, val.Type)
			server.sessionState.Initialized = true
			break
		case *godap.OutputEvent:
			log.Printf("OutputEvent(%2d): category: %s, group: %s, output: %s", val.Seq, val.Body.Category, val.Body.Group, val.Body.Output)
		case *godap.ModuleEvent:
			log.Printf("ModuleEvent(%2d): module: %v, reason: %s", val.Seq, val.Body.Module, val.Body.Reason)
		case *godap.ProcessEvent:
			log.Printf("ProcessEvent(%2d): name: %v, start_method: %s", val.Seq, val.Body.Name, val.Body.StartMethod)
		case *godap.ThreadEvent:
			log.Printf("ThreadEvent(%2d): reason: %v, thread_id: %d", val.Seq, val.Body.Reason, val.Body.ThreadId)
		case *godap.StoppedEvent:
			log.Printf("StoppedEvent(%2d): reason: %v, thread_id: %d", val.Seq, val.Body.Reason, val.Body.ThreadId)
		case *godap.BreakpointEvent:
			log.Printf("BreakpointEvent(%2d): reason: %v, file: %s, line: %d", val.Seq, val.Body.Reason, val.Body.Breakpoint.Source.Name, val.Body.Breakpoint.Line)


		case godap.EventMessage:
			log.Printf("Unhandled event: %T", val)
		case *godap.Response:
			log.Printf("Unhandled response: %T", val)
		}
	}
}

func (s *DapServer) HandleGenericResponse(res *dap.Response) {
	// responseSeq := res.GetSeq()
	requestSeq := res.GetResponse().RequestSeq
	// command := res.GetResponse().Command
	log.Printf("Removing pending request %v as it now has a response", requestSeq)
	s.mu.Lock()
	if _, exists := s.pending[requestSeq]; exists {
		delete(s.pending, requestSeq)
	}
	s.mu.Unlock()
}
