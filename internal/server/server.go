package server

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/Mamsheikh/tcp-chat/internal/protocol"
	"github.com/Mamsheikh/tcp-chat/internal/ratelimit"
)

type Server struct {
	listener net.Listener
	rooms    sync.Map
	ctx      context.Context
	cancel   context.CancelFunc
}

func NewServer(addr string) (*Server, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Server{
		listener: listener,
		ctx:      ctx,
		cancel:   cancel,
	}, nil
}

func (s *Server) Start() {
	go func() {
		<-s.ctx.Done()
		s.listener.Close()
	}()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}

		go s.handleConnection(conn)

	}
}

func (s *Server) Stop() {
	s.cancel()
}

func (s *Server) handleConnection(conn net.Conn) {
	ratelimiter := ratelimit.NewRateLimiter(100, time.Second)
	defer ratelimiter.Stop()

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}
	decoded, err := protocol.Decode(buf[:n])
	if err != nil {
		return
	}
	if decoded.Type == protocol.TypeJoin {
		client := NewClient(conn, decoded.Payload)
		room, _ := s.rooms.LoadOrStore(decoded.Room, NewRoom(decoded.Room))
		r := room.(*Room)
		r.Add(client)
		go client.writePump()

		for msg := range client.readPump() {
			switch msg.Type {
			case protocol.TypeMsg:
				if ratelimiter.Allow() {

					r.Broadcast(msg.Encode(), client)
				} else {
					rateLimitMsg := protocol.Message{
						Type:    protocol.TypeMsg,
						Room:    decoded.Room,
						Payload: "429 - Too Many Requests",
					}
					client.send <- rateLimitMsg.Encode()
				}
			case protocol.TypeLeave:
				r.Remove(client)
				ratelimiter.Stop()
				client.Close()
				return
			}
		}
		r.Remove(client)
		ratelimiter.Stop()
		client.Close()

	}
}
