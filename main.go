package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type server struct {
	addr string
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" && r.URL.Path == "/users" {
		userList := make([]User, 0, len(users))

		for _, user := range users {
			userList = append(userList, user)
		}

		writeJSON(w, http.StatusOK, userList)
		return
	}

	if r.Method == "GET" {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) == 3 && parts[1] == "users" {
			id := parts[2]

			user, exist := users[id]
			if !exist {
				http.Error(w, "User not found", http.StatusNotFound)
				return
			}

			writeJSON(w, http.StatusOK, user)

			return
		}
	}

	if r.Method == "POST" && r.URL.Path == "/users" {
		var request CreateUserRequest

		err := json.NewDecoder(r.Body).Decode(&request)
		if err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(request.Name) == "" {
			http.Error(w, "name shouldnt be empty", http.StatusBadRequest)
			return
		}

		newID := uuid.New().String()
		newUser := User{
			ID:   newID,
			Name: request.Name,
		}

		users[newID] = newUser

		writeJSON(w, http.StatusCreated, newUser)
		return
	}

	http.Error(w, "Not Found", http.StatusNotFound)
}

func main() {
	srv := &server{
		addr: ":8080",
	}
	log.Println("Server is running....")

	http.ListenAndServe(srv.addr, srv)
}
