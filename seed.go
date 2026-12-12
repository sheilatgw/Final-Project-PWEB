package main

import (
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func seedAdmin() {
	name := os.Getenv("ADMIN_NAME")
	email := os.Getenv("ADMIN_EMAIL")
	password := os.Getenv("ADMIN_PASSWORD")

	if name == "" || email == "" || password == "" {
		log.Fatal("ADMIN_NAME, ADMIN_EMAIL, and ADMIN_PASSWORD are required")
	}

	if len(password) < 8 {
		log.Fatal("Admin password must be at least 8 characters")
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		log.Fatal("Failed to hash admin password:", err)
	}

	_, err = db.Exec(`
        INSERT IGNORE INTO users (name, email, password_hash, role)
        VALUES (?, ?, ?, 'admin')
    `, name, email, string(passwordHash))

	if err != nil {
		log.Fatal("Failed to seed admin:", err)
	}

	log.Println("Admin seed completed")
}
