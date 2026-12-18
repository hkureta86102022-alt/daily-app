package repository

import (
	"All-App/model"
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"slices"
	"time"

	"github.com/google/uuid"
)

func StartMessageWorkers(ctx context.Context, chatDB *sql.DB, dbjobs <-chan []byte, workerCount int) {
	if workerCount <= 0 {
		workerCount = 1
	}

	for i := 0; i < workerCount; i++ {
		go func(workerID int) {
			for {
				select {
				case <-ctx.Done():
					return
				case raw, ok := <-dbjobs:
					if !ok {
						return
					}

					var msg model.Message
					if err := json.Unmarshal(raw, &msg); err != nil {
						log.Printf("[worker %d] unmarshal error: %v", workerID, err)
						continue
					}

					msgID, err := uuid.NewV7()
					if err != nil {
						log.Printf("[worker %d] uuid v7 error: %v", workerID, err)
						continue
					}

					room := msg.Room
					if room == "" {
						room = "general"
					}

					sentAt, err := time.Parse(time.RFC3339, msg.Time)
					if err != nil {
						sentAt = time.Now().UTC()
					} else {
						sentAt = sentAt.UTC()
					}

					dbCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
					_, err = chatDB.ExecContext(
						dbCtx,
						`INSERT INTO messages (message_id, room, client_id, sender_name, body, sent_at) VALUES ($1, $2, $3, $4, $5, $6)`,
						msgID.String(),
						room,
						msg.ID,
						msg.Name,
						msg.Message,
						sentAt,
					)
					cancel()
					if err != nil {
						log.Printf("[worker %d] insert error: %v", workerID, err)
					}
				}
			}
		}(i)
	}
}
func GetRecentMessagesByRoom(ctx context.Context, db *sql.DB, room string, limit int) ([]model.Message, error) {
	if limit <= 0 {
		limit = 50
	}

	const query = `
		SELECT COALESCE(message_id::text, ''), room, sender_name, body, sent_at
		FROM messages
		WHERE room = $1
		ORDER BY id DESC
		LIMIT $2
	`

	rows, err := db.QueryContext(ctx, query, room, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := make([]model.Message, 0)
	for rows.Next() {
		var m model.Message
		var sentAt time.Time
		if err := rows.Scan(&m.ID, &m.Room, &m.Name, &m.Message, &sentAt); err != nil {
			return nil, err
		}
		m.Time = sentAt.UTC().Format(time.RFC3339)
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	slices.Reverse(msgs)

	return msgs, nil
}
