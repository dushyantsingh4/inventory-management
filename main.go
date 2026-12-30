package main

import (
	"inventory-management/internal/category"
	"inventory-management/internal/database"
	"inventory-management/internal/middleware"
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
	categoryRepo := category.NewRepository(db)
	tokenManager, err := token.NewManager(os.Getenv("JWT_SECRET"))
	if err != nil {
		log.Fatal("Failed to initialize token manager:", err)
	}

	authMiddleware := middleware.NewAuthMiddleware(tokenManager)
	userHandler := user.NewHandler(userRepo, tokenManager)
	categoryHandler := category.NewHandler(categoryRepo)
	mux := http.NewServeMux()
	mux.Handle("GET /me", authMiddleware.Authenticate(http.HandlerFunc(userHandler.GetMe)))
	mux.Handle("POST /categories", middleware.Chain(
		http.HandlerFunc(categoryHandler.Create),
		authMiddleware.Authenticate,
		middleware.AdminAccessRequired,
	))
	mux.Handle("GET /categories", middleware.Chain(
		http.HandlerFunc(categoryHandler.List),
		authMiddleware.Authenticate,
		middleware.StaffAccessRequired,
	))
	mux.Handle("GET /categories/{id}", middleware.Chain(
		http.HandlerFunc(categoryHandler.GetByID),
		authMiddleware.Authenticate,
		middleware.StaffAccessRequired,
	))
	mux.Handle("PUT /categories/{id}", middleware.Chain(
		http.HandlerFunc(categoryHandler.Update),
		authMiddleware.Authenticate,
		middleware.ManagerAccessRequired,
	))
	mux.Handle("DELETE /categories/{id}", middleware.Chain(
		http.HandlerFunc(categoryHandler.Delete),
		authMiddleware.Authenticate,
		middleware.AdminAccessRequired,
	))
	mux.HandleFunc("POST /login", userHandler.LoginUser)
	mux.HandleFunc("POST /register", userHandler.RegisterUser)
	handler := middleware.Logger(mux)
	log.Println("Server started on port: 8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
