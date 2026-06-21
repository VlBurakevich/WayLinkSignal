package signaling

import (
	"encoding/json"
	"log/slog"

	"github.com/gorilla/websocket"
)

type Hub struct {
	rooms map[string][]*Client

	broadcast chan *Event

	register chan *Client

	unregister chan *Client
}

type Event struct {
	Sender  *Client
	Message []byte
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string][]*Client),
		broadcast:  make(chan *Event),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	slog.Warn("Room dispatcher (Hub) successfully started")
	for {
		select {
		case client := <-h.register:
			h.handleRegister(client)
		}
	}
}

func (h *Hub) handleRegister(client *Client) {
	roomID := client.room

	if len(h.rooms[roomID]) > 0 {
		firstClient := h.rooms[roomID][0]

		if client.pinHash != firstClient.pinHash {
			slog.Warn("Hub: invalid PIN attempt", slog.String("room", roomID))
			sendErrorMessage(client, "Invalid PIN code")
			_ = client.conn.Close()
			return
		}
	}

	if len(h.rooms[roomID]) >= 2 {
		slog.Warn("Hub: Комната %s заполнена", roomID)
		sendErrorMessage(client, "Room is full")
		_ = client.conn.Close()
		return
	}

	h.rooms[roomID] = append(h.rooms[roomID], client)
	slog.Info("Hub: peer successfully joined",
		slog.String("room", roomID),
		slog.Int("total_peers", len(h.rooms[roomID])),
	)
}

func (h *Hub) handleUnregister(client *Client) {
	roomID := client.room
	clients := h.rooms[roomID]

	for i, c := range clients {
		if c == client {
			h.rooms[roomID] = append(clients[:i], clients[i+1:]...)
			slog.Info("Hub: peer left the room",
				slog.String("role", client.role),
				slog.String("room", roomID),
			)
			break
		}
	}
	if len(h.rooms[roomID]) == 0 {
		delete(h.rooms, roomID)
		slog.Info("Hub: room is empty and has been destroyed", slog.String("room", roomID))
	}
}

func (h *Hub) handleBroadcast(event *Event) {
	roomID := event.Sender.room
	clients := h.rooms[roomID]

	for _, client := range clients {
		if client != event.Sender {
			select {
			case client.send <- event.Message:
			default:
				close(client.send)
				h.handleUnregister(client)
			}
		}
	}
}

func (h *Hub) RegisterChannel() chan<- *Client {
	return h.register
}

func sendErrorMessage(client *Client, errMsg string) {
	msg := Message{
		Type:    MsgError,
		Payload: errMsg,
	}

	bytes, err := json.Marshal(msg)
	if err != nil {
		slog.Error("Failed to marshal error message", "error", err, "payload", errMsg)
		return
	}

	if err := client.conn.WriteMessage(websocket.TextMessage, bytes); err != nil {
		slog.Debug("Failed to send error to client (connection might be closed)", "error", err)
	}
}
