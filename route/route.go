package route

import (
	"All-App/handler"
	"All-App/repository"
	"context"
	"database/sql"
	"net/http"

	"github.com/gorilla/websocket"
)

func NewRouter(
	parentCtx context.Context,
	repo repository.TodoRepository,
	dbjobs chan<- []byte,
	upgrader websocket.Upgrader,
	chatDB *sql.DB,
	authHandler *handler.AuthHandler,
	sessionRepo *repository.SessionRepository,
	userRepo *repository.UserRepository,
) *http.ServeMux {

	mux := http.NewServeMux()
	h := handler.NewHandler(repo)
	hub := handler.NewHub(dbjobs)
	go hub.Run(parentCtx)

	mux.HandleFunc("GET /todos/rows", h.GetTodos)
	mux.HandleFunc("GET /todos/list", h.List)
	mux.HandleFunc("POST /todos/create", h.CreateTodos)
	mux.HandleFunc("POST /todos/delete", h.DeleteTodos)
	mux.HandleFunc("POST /todos/update", h.UpdateTodos)

	if authHandler != nil && sessionRepo != nil && userRepo != nil {
		mux.HandleFunc("GET /auth/google/login", authHandler.GoogleLogin)
		mux.HandleFunc("GET /auth/google/callback", authHandler.GoogleCallback)
		mux.HandleFunc("GET /api/me", handler.RequireAuth(sessionRepo, userRepo, authHandler.Me))
		mux.HandleFunc("POST /auth/logout", authHandler.Logout)
	}

	mux.HandleFunc("/ws", handler.ServeWS(parentCtx, hub, upgrader))
	mux.HandleFunc("GET /api/messages", handler.GetMessages(chatDB))
	mux.HandleFunc("GET /api/weather", handler.GetWeather())
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/test1.html")
	})
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/login.html")
	})

	return mux
}
