package main
import (
	godap "github.com/google/go-dap"
)

func RunMock(ds *DapServer) {
	ds.SendWhenReady(func(seq int) godap.Message {
		return NewInitializeRequest(seq)
	}, func(s *SessionState) bool {
		return true
	})
	ds.SendWhenReady(func(seq int) godap.Message {
		return NewLaunchRequest("./c/main", seq);
	}, func(s *SessionState) bool {
		return true
	})
	ds.SendWhenReady(func(seq int) godap.Message {
		return NewSetBreakpointsRequest(seq, "c/main.c", 6)
	}, func(s *SessionState) bool {
		return s.Initialized
	})
	ds.SendWhenReady(func(seq int) godap.Message {
		return NewConfigurationDoneRequest(seq)
	}, func(s *SessionState) bool {
		return s.BreakpointsSet
	})
	ds.SendWhenReady(func(seq int) godap.Message {
		return NewContinueRequest(seq, 1) // hardcoded threadid for now
	}, func(s *SessionState) bool {
		return s.Configured
	})
}
