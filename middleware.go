package main

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/gorilla/csrf"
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

		if err == sql.ErrNoRows {
			_ = clearSessionCookie(w, r)

			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Unauthorized",
			})
			return
		}

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to authenticate user",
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

func csrfTokenHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"csrf_token": csrf.Token(r),
	})
}

func requireAdminPage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, valid := getSessionUserID(r)

		if !valid {
			renderAccessDenied(w)
			return
		}

		var role string

		err := db.QueryRow(`
			SELECT role
			FROM users
			WHERE id = ?
		`, userID).Scan(&role)

		if err == sql.ErrNoRows {
			_ = clearSessionCookie(w, r)
			renderAccessDenied(w)
			return
		}

		if err != nil {
			http.Error(
				w,
				"Internal Server Error",
				http.StatusInternalServerError,
			)
			return
		}

		if role != "admin" {
			renderAccessDenied(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func renderAccessDenied(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)

	w.Write([]byte(`
		<!DOCTYPE html>
		<html lang="en">
		<head>
			<meta charset="UTF-8">
			<meta name="viewport" content="width=device-width, initial-scale=1.0">
			<title>Access Denied — SEPH0RA</title>
			<script src="https://cdn.tailwindcss.com"></script>
		</head>
		<body class="min-h-screen bg-[#f7f6f3] flex items-center justify-center p-6">
			<div class="text-center">
				<p class="text-sm tracking-[0.3em] text-gray-400">SEPH0RA</p>
				<h1 class="mt-6 text-5xl font-bold">403</h1>
				<h2 class="mt-3 text-xl font-semibold">Access Denied</h2>
				<p class="mt-2 text-sm text-gray-500">
					You don't have permission to access this page.
				</p>
				<a href="/" class="inline-block mt-8 bg-[#171614] px-6 py-3 text-sm text-white">
					Back to Home
				</a>
			</div>
		</body>
		</html>
	`))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set(
			"Permissions-Policy",
			"camera=(), microphone=(), geolocation=()",
		)

		next.ServeHTTP(w, r)
	})
}

func requireCustomer(next http.Handler) http.Handler {
	return requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(userContextKey).(User)

		if !ok || user.Role != "customer" {
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "Customer access required",
			})
			return
		}

		next.ServeHTTP(w, r)
	}))
}

func requireCustomerPage(next http.Handler) http.Handler {
	return requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(userContextKey).(User)

		if !ok || user.Role != "customer" {
			renderAccessDenied(w)
			return
		}

		next.ServeHTTP(w, r)
	}))
}
