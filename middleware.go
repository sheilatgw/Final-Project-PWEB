package main

import (
	"context"
	"net/http"
)

type contextKey string

const userContextKey contextKey = "user"

func requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, valid := getSessionUserID(r)

		if !valid {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Unauthorized",
			})
			return
		}

		var user User

		err := db.QueryRow(`
			SELECT id, name, email, role, created_at
			FROM users
			WHERE id = ?
		`, userID).Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Role,
			&user.CreatedAt,
		)

		if err != nil {
			_ = clearSessionCookie(w, r)

			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "User not found",
			})
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requireAdmin(next http.Handler) http.Handler {
	return requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(userContextKey).(User)

		if !ok || user.Role != "admin" {
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "Admin access required",
			})
			return
		}

		next.ServeHTTP(w, r)
	}))
}

func meHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userContextKey).(User)

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthorized",
		})
		return
	}

	writeJSON(w, http.StatusOK, user)
}
