package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	godap "github.com/google/go-dap"
)

func main() {
	cs := NewDapServer()
	http.HandleFunc("/ws", cs.WSHandle)

	s := &http.Server{
		Addr: ":8080",
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
	}

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		s.Shutdown(ctx)
	}()

	log.Println("Websocket server starting on :8080")
	cs.StartDap()
	cs.SendWhenReady(func(seq int) godap.Message {
		return NewInitializeRequest(seq)
	}, func(s *SessionState) bool {
		return true
	})
	cs.SendWhenReady(func(seq int) godap.Message {
		return NewSetBreakpointsRequest(seq)
	}, func(s *SessionState) bool {
		return s.Initialized
	})
	cs.SendWhenReady(func(seq int) godap.Message {
		return NewConfigurationDoneRequest(seq)
	}, func(s *SessionState) bool {
		return s.BreakpointsSet
	})
	// cs.Send(cs.CreateRequest(&NewLaunchRequest("somexe").Request))
	if err := s.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP server error: %v", err)
	}
	log.Println("Server stopped")
}
