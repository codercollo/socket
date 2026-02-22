package websocket

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
)

func TestWebSocketServer(t *testing.T) {
	// Spin up local test HTTP server
	server := httptest.NewServer(http.HandlerFunc(HandleClients))
	defer server.Close()

	// Convert HTTP url to WebSocket url
	u := "ws" + strings.TrimPrefix(server.URL, "http")

	// Connect to the WebSocket server
	socket, _, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer socket.Close()

	// Build and send test message
	m := Message{Message: "hello"}
	if err := socket.WriteJSON(&m); err != nil {
		t.Fatalf("failed to send: %v", err)
	}

	// Read broadcast response
	var received Message // ← just Message, no package prefix
	if err := socket.ReadJSON(&received); err != nil {
		t.Fatalf("failed to read: %v", err)
	}

	// Assert sent and received match
	assert.Equal(t, "hello", received.Message)
}
