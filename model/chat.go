package model

import (
	"github.com/gorilla/websocket"
)

type User struct {
	ID   string
	Name string
	Conn *websocket.Conn
}

type Message struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Room    string `json:"room"`
	Message string `json:"message"`
	Time    string `json:"time"`
}

type Broadcastmumder struct {
	Type string
	User []string
}
