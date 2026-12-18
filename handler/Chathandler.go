package handler

import (
	"All-App/model"
	"All-App/repository"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type RoomMessage struct {
	Room    string
	Payload []byte
}

type Client struct {
	id       string
	name     string
	room     string
	hub      *Hub
	sendCh   chan []byte
	conn     *websocket.Conn
	syncOnce sync.Once
}

type Hub struct {
	rooms      map[string]map[string]*Client
	resister   chan *Client
	unresister chan *Client
	broadcast  chan RoomMessage

	dbjobs chan<- []byte
}

func NewHub(dbjobs chan<- []byte) *Hub {
	return &Hub{
		rooms:      make(map[string]map[string]*Client),
		resister:   make(chan *Client),
		unresister: make(chan *Client),
		broadcast:  make(chan RoomMessage, 64),
		dbjobs:     dbjobs,
	}
}

func newclient(id string, name string, hub *Hub, room string, conn *websocket.Conn) *Client {
	return &Client{
		id:     id,
		name:   name,
		room:   room,
		hub:    hub,
		sendCh: make(chan []byte, 64),
		conn:   conn,
	}
}

func (c *Client) CloseCh() {
	c.syncOnce.Do(func() {
		close(c.sendCh)
	})
}
func (h *Hub) addclient(c *Client) {
	if h.rooms[c.room] == nil {
		h.rooms[c.room] = make(map[string]*Client)
	}
	h.rooms[c.room][c.id] = c
}
func (h *Hub) removeclient(c *Client) {
	roomClients, ok := h.rooms[c.room]
	if !ok {
		return
	}
	if _, ok := roomClients[c.id]; ok {
		delete(roomClients, c.id)
		c.CloseCh()
	}

	if len(roomClients) == 0 {
		delete(roomClients, c.room)
	}
}

func (h *Hub) roomCounter(room string) int {
	return len(h.rooms[room])
}

func (h *Hub) sendToRoom(room string, payload []byte) {
	roomClients, ok := h.rooms[room]
	if !ok {
		return
	}
	for _, c := range roomClients {
		select {
		case c.sendCh <- payload:
		default:
			log.Printf("send channel queue full, room=%s client=%s disconnected", room, c.id)
			h.removeclient(c)
		}
	}
}

func (h *Hub) Run(parentCtx context.Context) {
	defer func() {
		for _, roomClienrt := range h.rooms {
			for _, c := range roomClienrt {
				h.removeclient(c)
			}

		}
		log.Printf("Hub stopped")
	}()

	for {
		select {
		case <-parentCtx.Done():
			return

		case c := <-h.resister:
			h.addclient(c)
			count := h.roomCounter(c.room)
			log.Printf("%s joined (online %d , Room %s)", c.name, count, c.room)
			joinMsg := []byte(fmt.Sprintf("入室:%s(online %d)", c.name, count))
			h.sendToRoom(c.room, joinMsg)
			h.broadcastNumber(c.room)

		case c := <-h.unresister:
			h.removeclient(c)
			count := h.roomCounter(c.room)
			log.Printf("%s left (online %d , Room %s)", c.name, count, c.room)
			leaveMsg := []byte(fmt.Sprintf("退室:%s(online %d)", c.name, count))
			h.sendToRoom(c.room, leaveMsg)
			h.broadcastNumber(c.room)
		case msg := <-h.broadcast:

			select {
			case h.dbjobs <- msg.Payload:
			default:
				log.Println("db queue full,skip save")
			}
			h.sendToRoom(msg.Room, msg.Payload)

		}
	}
}

func ServeWS(parentCtx context.Context, hub *Hub, upgrader websocket.Upgrader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		room := r.URL.Query().Get("room")
		if name == "" {
			name = "Guest"
		}
		if room == "" {
			room = "general"
		}
		select {
		case <-parentCtx.Done():
			http.Error(w, "shutdown", http.StatusServiceUnavailable)
			return
		default:
		}

		connID, err := uuid.NewV7()
		if err != nil {
			http.Error(w, "failed to generate id", http.StatusInternalServerError)
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		client := newclient(connID.String(), name, hub, room, conn)
		select {
		case hub.resister <- client:
		case <-parentCtx.Done():
			_ = conn.Close()
			return
		}

		go client.writePump(parentCtx)
		go client.readpump(parentCtx)

	}
}

func (c *Client) readpump(parentCtx context.Context) {
	defer func() {
		select {
		case c.hub.unresister <- c:
		case <-parentCtx.Done():
		}
		_ = c.conn.Close()
	}()

	for {
		select {
		case <-parentCtx.Done():
			return
		default:
		}

		_, message, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("read error: %s:%s:%v", c.id, c.name, err)
			return
		}

		msg := &model.Message{
			ID:      c.id,
			Room:    c.room,
			Name:    c.name,
			Message: string(message),
			Time:    time.Now().Format(time.RFC3339),
		}
		payload, err := json.Marshal(msg)
		if err != nil {
			log.Printf("marshal error : %v", err)
			return
		}
		select {
		case c.hub.broadcast <- RoomMessage{Room: c.room, Payload: payload}:
		case <-parentCtx.Done():
			return
		}
	}
}

func (c *Client) writePump(parentCtx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case <-parentCtx.Done():
			return

		case message, ok := <-c.sendCh:
			if !ok {
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("Error:%v", err)
				return
			}

		case <-ticker.C:
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("Websocket disconnected")
				return
			}
		}
	}
}

func (h *Hub) broadcastNumber(room string) {
	roomClient := h.rooms[room]
	u := make([]string, 0, len(roomClient))
	for _, c := range roomClient {
		u = append(u, c.name)
	}

	t := model.Broadcastmumder{
		Type: "user",
		User: u,
	}

	b, err := json.Marshal(t)
	if err != nil {
		return
	}

	h.sendToRoom(room, b)
}

func GetMessages(chatDB *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		room := r.URL.Query().Get("room")
		if room == "" {
			room = "general"
		}
		msgs, err := repository.GetRecentMessagesByRoom(r.Context(), chatDB, room, 50)
		if err != nil {
			log.Printf("get messages error(room=%s): %v", room, err)
			http.Error(w, "failed to load messages", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(msgs); err != nil {
			log.Printf("encode messages error: %v", err)
		}
	}
}
