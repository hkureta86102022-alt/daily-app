package main

import (
	"All-App/db"
	"All-App/handler"
	"All-App/repository"
	"All-App/route"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error:%v", err)
	}

	conn, err := db.OpenPostgresDB("ALL_DB_")
	if err != nil {
		fmt.Printf("Error:%v\n", err)
		return
	}
	defer conn.Close()
	log.Println("DB Connected Successfully")

	d := repository.NewRepository(conn)

	userRepo := repository.NewUserRepository(conn)
	sessionRepo := repository.NewSessionRepository(conn)

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")
	if redirectURL == "" {
		redirectURL = "http://localhost:8080/auth/google/callback"
	}

	authHandler := handler.NewAuthHandler(
		userRepo,
		sessionRepo,
		clientID,
		clientSecret,
		redirectURL,
	)

	parentCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbjobs := make(chan []byte, 64)
	repository.StartMessageWorkers(parentCtx, conn, dbjobs, 3)

	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	mux := route.NewRouter(parentCtx, d, dbjobs, upgrader, conn, authHandler, sessionRepo, userRepo)

	if err = http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
