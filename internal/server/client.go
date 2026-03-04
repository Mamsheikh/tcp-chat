package server

import (
	"net"

	"github.com/Mamsheikh/tcp-chat/internal/protocol"
)

type Client struct {
	conn net.Conn
	name string
	room string
	send chan []byte
}

func (c *Client) writePump() {
	for msg := range c.send {
		_, err := c.conn.Write(msg)
		if err != nil {
			return
		}
	}
}

func (c *Client) readPump() <-chan *protocol.Message {
	out := make(chan *protocol.Message)
	go func() {
		defer close(out)
		for {
			buf := make([]byte, 1024)
			n, err := c.conn.Read(buf)
			if err != nil {
				return
			}
			decoded, err := protocol.Decode(buf[:n])
			if err != nil {
				return
			}
			out <- decoded
		}
	}()

	return out
}

func (c *Client) Close() {
	c.conn.Close()
	close(c.send)
}
func NewClient(conn net.Conn, name string) *Client {
	return &Client{
		conn: conn,
		name: name,
		room: "",
		send: make(chan []byte, 256),
	}
}
