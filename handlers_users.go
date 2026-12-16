package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func registerHandler(w http.ResponseWriter, r *http.Request) {
	var request RegisterRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))

	if request.Name == "" || request.Email == "" || len(request.Password) < 8 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Name, email, and password are required. Password must be at least 8 characters.",
		})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(request.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to process password",
		})
		return
	}

	result, err := db.Exec(`
		INSERT INTO users (name, email, password_hash)
		VALUES (?, ?, ?)
	`, request.Name, request.Email, string(passwordHash))

	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "Email is already registered",
		})
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to create user",
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Registration successful",
		"user": User{
			ID:    uint(id),
			Name:  request.Name,
			Email: request.Email,
			Role:  "customer",
		},
	})
}


func loginHandler(w http.ResponseWriter, r *http.Request) {
	var request LoginRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(request.Email))

	if email == "" || request.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Email and password are required",
		})
		return
	}

	var user User
	var passwordHash string

	err := db.QueryRow(`
		SELECT id, name, email, password_hash, role, created_at
		FROM users
		WHERE email = ?
	`, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&passwordHash,
		&user.Role,
		&user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Invalid email or password",
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to authenticate user",
		})
		return
	}

	if bcrypt.CompareHashAndPassword(
		[]byte(passwordHash),
		[]byte(request.Password),
	) != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Invalid email or password",
		})
		return
	}

	if err := setSessionCookie(w, r, user.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to create session",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Login successful",
		"user":    user,
	})
}


func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if err := clearSessionCookie(w, r); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to logout",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Logout successful",
	})
}

func getUsersListHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT id, name, email, role, created_at
		FROM users
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve users",
		})
		return
	}
	defer rows.Close()

	userList := make([]User, 0)

	for rows.Next() {
		var user User

		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Role,
			&user.CreatedAt,
		); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to read users",
			})
			return
		}

		userList = append(userList, user)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to read users",
		})
		return
	}

	writeJSON(w, http.StatusOK, userList)
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid user ID",
		})
		return
	}

	var user User

	err = db.QueryRow(`
		SELECT id, name, email, role, created_at
		FROM users
		WHERE id = ?
	`, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Role,
		&user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "User not found",
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve user",
		})
		return
	}

	writeJSON(w, http.StatusOK, user)
}
