package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	if os.Getenv("SESSION_SECRET") == "" {
		log.Fatal("SESSION_SECRET environment variable is required")
	}

	connectDatabase()
	defer db.Close()

	if os.Getenv("SEED_ADMIN") == "true" {
		seedAdmin()
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /auth/register", registerHandler)
	mux.HandleFunc("POST /auth/login", loginHandler)
	mux.Handle("POST /auth/logout", requireAuth(http.HandlerFunc(logoutHandler)))
	mux.Handle("GET /auth/me", requireAuth(http.HandlerFunc(meHandler)))

	mux.Handle("GET /users", requireAdmin(http.HandlerFunc(getUsersListHandler)))
	mux.Handle("GET /users/{id}", requireAdmin(http.HandlerFunc(getUserHandler)))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/index.html")
	})

	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/login.html")
	})

	mux.Handle("GET /admin", requireAdminPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/admin.html")
	})))

	mux.HandleFunc("GET /register", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/register.html")
	})

	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))

	log.Println("Server is running on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
