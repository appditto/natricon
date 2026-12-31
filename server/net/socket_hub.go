package net

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golang/glog"
	"github.com/gorilla/websocket"
)

const (
	socketPingInterval = 20 * time.Second
	socketPingTimeout  = 60 * time.Second
	socketWriteTimeout = 10 * time.Second
	socketReadLimit    = 1024
	socketSendBuffer   = 16
)

var socketUpgrader = websocket.Upgrader{
	// Everything sent here is public, so any site may listen
	CheckOrigin: func(*http.Request) bool { return true },
}

// SocketHub pushes events to the website, in the socket.io (Engine.IO 3)
// format that utils/socket.js reads. Broadcast never waits for a client,
// because refunds are issued right after it.
type SocketHub struct {
	mu      sync.Mutex
	clients map[*socketClient]struct{}
	lastID  atomic.Uint64
}

type socketClient struct {
	conn *websocket.Conn
	send chan []byte
}

func NewSocketHub() *SocketHub {
	return &SocketHub{clients: map[*socketClient]struct{}{}}
}

func (h *SocketHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := socketUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	id := strconv.FormatUint(h.lastID.Add(1), 10)
	c := &socketClient{conn: conn, send: make(chan []byte, socketSendBuffer)}
	c.send <- []byte(fmt.Sprintf(`0{"sid":"%s","upgrades":[],"pingInterval":%d,"pingTimeout":%d}`,
		id, socketPingInterval.Milliseconds(), socketPingTimeout.Milliseconds()))
	c.send <- []byte("40")
	c.send <- []byte(fmt.Sprintf(`42["connected","%s"]`, id))

	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()

	go c.write()
	h.read(c)
}

// Broadcast sends an event to every client and drops those that can't keep up
func (h *SocketHub) Broadcast(event string, data any) {
	payload, err := json.Marshal([]any{event, data})
	if err != nil {
		glog.Errorf("Couldn't serialize %s %s", event, err)
		return
	}
	message := append([]byte("42"), payload...)
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		h.queue(c, message)
	}
}

// queue must be called with the lock held
func (h *SocketHub) queue(c *socketClient, message []byte) {
	if _, ok := h.clients[c]; !ok {
		return
	}
	select {
	case c.send <- message:
	default:
		h.drop(c)
	}
}

// drop must be called with the lock held
func (h *SocketHub) drop(c *socketClient) {
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
}

// read answers pings and ignores everything else a client sends
func (h *SocketHub) read(c *socketClient) {
	defer func() {
		h.mu.Lock()
		h.drop(c)
		h.mu.Unlock()
	}()
	c.conn.SetReadLimit(socketReadLimit)
	for {
		c.conn.SetReadDeadline(time.Now().Add(socketPingTimeout))
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if len(message) > 0 && message[0] == '2' {
			h.mu.Lock()
			h.queue(c, append([]byte("3"), message[1:]...))
			h.mu.Unlock()
		}
	}
}

func (c *socketClient) write() {
	defer c.conn.Close()
	for message := range c.send {
		c.conn.SetWriteDeadline(time.Now().Add(socketWriteTimeout))
		if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
			return
		}
	}
}
