package transport

import (
	"WayLinkSignal/internal/signaling"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ServeWS(hub *signaling.Hub, w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room")
	pin := r.URL.Query().Get("pin")

	if roomID == "" || pin == "" {
		http.Error(w, "Missing room or pin parameters", http.StatusBadRequest)
		return
	}

	hash := sha256.Sum256([]byte(pin))
	pinHash := fmt.Sprintf("%x", hash)

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("Transport: failed to upgrade protocol to websocket", "error", err)
		return
	}

	client := signaling.NewClient(hub, conn, roomID, "peer", pinHash)

	hub.RegisterChannel() <- client

	go client.WritePump()
	go client.ReadPump()
}
