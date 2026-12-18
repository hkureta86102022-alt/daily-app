package handler

import (
	"context"
	"net/http"
	"time"

	"All-App/model"
	"All-App/repository"
)

type ctxKey string

const currentUserKey ctxKey = "currentUser"

func CurrentUserFromContext(ctx context.Context) (*model.AuthUser, bool) {
	u, ok := ctx.Value(currentUserKey).(*model.AuthUser)
	return u, ok
}

func RequireAuth(
	sessionRepo *repository.SessionRepository,
	userRepo *repository.UserRepository,
	next http.HandlerFunc,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil || cookie.Value == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := r.Context()

		sess, err := sessionRepo.GetByID(ctx, cookie.Value)
		if err != nil || sess == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if !sess.ExpiresAt.IsZero() && time.Now().UTC().After(sess.ExpiresAt) {
			http.Error(w, "session expired", http.StatusUnauthorized)
			return
		}

		user, err := userRepo.GetByID(ctx, sess.UserID)
		if err != nil || user == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctxWithUser := context.WithValue(ctx, currentUserKey, user)
		next(w, r.WithContext(ctxWithUser))
	}
}
