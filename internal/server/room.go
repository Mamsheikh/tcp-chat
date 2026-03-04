package server

import (
	"sync"
)

type Room struct {
	name    string
	clients map[*Client]bool
	mu      sync.RWMutex
}

func (r *Room) Add(client *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.clients[client] = true
}

func (r *Room) Remove(client *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.clients[client]; !exists {
		return
	}

	delete(r.clients, client)
}

func (r *Room) Broadcast(msg []byte, sender *Client) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for client := range r.clients {
		if client != sender {
			client.send <- msg
		}
	}
}

func NewRoom(name string) *Room {
	return &Room{
		name:    name,
		clients: map[*Client]bool{},
		mu:      sync.RWMutex{},
	}
}
