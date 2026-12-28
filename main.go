package main

import (
	"inventory-management/internal/database"
	"inventory-management/internal/token"
	"inventory-management/internal/user"
	"log"
	"net/http"
	"os"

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

	userRepo := user.NewRepository(db)
	tokenManager, err := token.NewManager(os.Getenv("JWT_SECRET"))
	if err != nil {
		log.Fatal("Failed to initialize token manager:", err)
	}

	userHandler := user.NewHandler(userRepo, tokenManager)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", userLogin)
	mux.HandleFunc("POST /register", userHandler.RegisterUser)
	log.Println("Server started on port: 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func userLogin(w http.ResponseWriter, r *http.Request) {
	// data, err := json.NewDecoder(r.Body).Decode("username")
}
