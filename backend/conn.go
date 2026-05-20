package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type Conn struct {
	ws     *websocket.Conn
	ctx    context.Context
	cancel context.CancelFunc
	send   chan []byte
}

func NewConn(ws *websocket.Conn) *Conn {
	ctx, cancel := context.WithCancel(context.Background())
	c := &Conn{
		ws: ws,
		ctx: ctx,
		cancel: cancel,
		send: make(chan []byte, 1024),
	}

	go c.readLoop()
	go c.writeLoop()
	return c
}

func (c *Conn) readLoop() {
	defer c.close()

	for {
		// typ, data, err := c.ws.Read(c.ctx)
		// if err != nil {
		// 	log.Printf("read error: %v", err)
		// 	return
		// }
		// log.Printf("type: %v", typ)
		// log.Printf("data: %v", string(data))
		var msg any
		err := wsjson.Read(c.ctx, c.ws, &msg)
		if err != nil {
			log.Printf("Failed to read: %v", err)
			return
		}

		c.handleMessage(msg)
	}
}

func (c *Conn) handleMessage(msg any) {
	log.Printf("msg: %v", msg)
	c.Send("hello")
	// c.send <- []byte("hello")
}

func (c *Conn) writeLoop() {
	defer c.close()

	for {
		select {
		case <-c.ctx.Done():
			return

		case msg := <-c.send:
			err := c.ws.Write(c.ctx, websocket.MessageText, msg)
			if err != nil {
				log.Printf("write error: %v", err)
				return
			}
		}
	}
}

func (c *Conn) close() {
	c.cancel()
	_ = c.ws.Close(websocket.StatusNormalClosure, "Closed")
}

func (c *Conn) Send(data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}

	select {
	case c.send <- b:
	case <-c.ctx.Done():
	}
}
