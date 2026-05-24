package main

import (
	"github.com/google/go-dap"
	"encoding/json"
)

type GdbLaunchArgs struct {
    Program string `json:"program"`
    StopOnEntry bool `json:"stopOnEntry"`
}

func NewInitializeRequest(seq int) *dap.InitializeRequest {
	return &dap.InitializeRequest{
		Request: dap.Request {
			ProtocolMessage: dap.ProtocolMessage {
				Seq: seq, /* setup later */
				Type: "request",
			},
			Command: "initialize",
		},
		Arguments: dap.InitializeRequestArguments{
			ClientID: "my-debugger",
			ClientName: "my-debugger",
			AdapterID: "gdb",
			LinesStartAt1: true,
			ColumnsStartAt1: true,
			PathFormat: "path",
		},
	}
}

func NewConfigurationDoneRequest(seq int) *dap.ConfigurationDoneRequest {
	return &dap.ConfigurationDoneRequest{
		Request: dap.Request{
			ProtocolMessage: dap.ProtocolMessage {
				Seq: seq, /* setup later */
				Type: "request",
			},
			Command: "configurationDone",
		},
		Arguments: &dap.ConfigurationDoneArguments {},
	}
}

func NewSetBreakpointsRequest(seq int, path string, line int) *dap.SetBreakpointsRequest {
	return &dap.SetBreakpointsRequest{
		Request: dap.Request {
			ProtocolMessage: dap.ProtocolMessage {
				Seq: seq, /* setup later */
				Type: "request",
			},
			Command: "setBreakpoints",
		},
		Arguments: dap.SetBreakpointsArguments {
			Source: dap.Source {
				Name: path,
				Path: path,
				SourceReference: 0,
			},
			Breakpoints: []dap.SourceBreakpoint {
				dap.SourceBreakpoint{
					Line: line,
				},
			},
			SourceModified: false,
		},
	}
}

func NewLaunchRequest(exe string, seq int) *dap.LaunchRequest {
	data, err := json.Marshal(GdbLaunchArgs{
		Program: exe,
		StopOnEntry: true,
	}) 
	if err != nil {
			panic(err)
	}
	return &dap.LaunchRequest{
		Request: dap.Request{
			ProtocolMessage: dap.ProtocolMessage {
				Seq: seq, /* setup later */
				Type: "request",
			},
			Command: "launch",
		},
		Arguments: data,
	}
}

func NewContinueRequest(seq int, threadId int) *dap.ContinueRequest {
	return &dap.ContinueRequest{
		Request: dap.Request{
			ProtocolMessage: dap.ProtocolMessage {
				Seq: seq,
				Type: "request",
			},
			Command: "continue",
		},
		Arguments: dap.ContinueArguments {
			ThreadId: threadId,
			SingleThread: true,
		},
	}
}
