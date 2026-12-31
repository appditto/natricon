package net

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func dialHub(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(url, "http")+"/socket.io/?EIO=3&transport=websocket", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func expect(t *testing.T, conn *websocket.Conn, want string) {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, got, err := conn.ReadMessage()
	if err != nil || string(got) != want {
		t.Fatalf("got %q (%v), want %q", got, err, want)
	}
}

func expectHandshake(t *testing.T, conn *websocket.Conn, id string) {
	t.Helper()
	expect(t, conn, `0{"sid":"`+id+`","upgrades":[],"pingInterval":20000,"pingTimeout":60000}`)
	expect(t, conn, "40")
	expect(t, conn, `42["connected","`+id+`"]`)
}

func TestSocketHub(t *testing.T) {
	hub := NewSocketHub()
	server := httptest.NewServer(hub)
	defer server.Close()

	a, b := dialHub(t, server.URL), (*websocket.Conn)(nil)
	expectHandshake(t, a, "1")
	b = dialHub(t, server.URL)
	expectHandshake(t, b, "2")

	// Pings are answered and anything else is ignored
	for _, message := range []string{"", "41", "40/x,", `459999999999999999-["a"]`, `42["a"`, "2"} {
		if err := a.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
			t.Fatal(err)
		}
	}
	expect(t, a, "3")

	hub.Broadcast("donation_event", map[string]string{"amount": "5"})
	expect(t, a, `42["donation_event",{"amount":"5"}]`)
	expect(t, b, `42["donation_event",{"amount":"5"}]`)

	// Clients that leave are forgotten
	a.Close()
	b.Close()
	for i := 0; ; i++ {
		hub.mu.Lock()
		left := len(hub.clients)
		hub.mu.Unlock()
		if left == 0 {
			break
		}
		if i == 100 {
			t.Fatalf("%d clients left", left)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestBroadcastDoesNotWaitForClients(t *testing.T) {
	hub := NewSocketHub()
	server := httptest.NewServer(hub)
	defer server.Close()
	// Connected, but never reads
	expectHandshake(t, dialHub(t, server.URL), "1")

	done := make(chan struct{})
	go func() {
		defer close(done)
		data := strings.Repeat("x", 1<<20)
		for i := 0; i < 50; i++ {
			hub.Broadcast("donation_event", data)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("broadcast is blocked by a client that doesn't read")
	}
}
