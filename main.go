package main

import (
	"encoding/json"
	"inventory-management/internal/database"
	"log"
	"log/slog"
	"net/http"

	"github.com/joho/godotenv"
)

type RegisterRequest struct {
	Username       string `json:"username"`
	Password       string `json:"password"`
	InvitationCode string `json:"invitationCode"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded")
	}

	db, err := database.Connect()

	if err != nil {
		log.Fatal("Database connection Failed:", err)
	}

	defer db.Close()
	log.Println("Database connected successfully")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", userLogin)
	mux.HandleFunc("POST /register", registerUser)
	log.Println("Server started on port: 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func userLogin(w http.ResponseWriter, r *http.Request) {
	// data, err := json.NewDecoder(r.Body).Decode("username")
}

func registerUser(w http.ResponseWriter, r *http.Request) {
	var registerRequest RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&registerRequest); err != nil {
		slog.Warn("Failed to decode registration request", "error", err, "method", r.Method, "path", r.URL.Path)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

}
