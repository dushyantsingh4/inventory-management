package main

import (
	"inventory-management/internal/category"
	"inventory-management/internal/database"
	"inventory-management/internal/middleware"
	"inventory-management/internal/router"
	"inventory-management/internal/token"
	"inventory-management/internal/user"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded")
	}

	db, err := database.Connect(os.Getenv("DB_URL"))

	if err != nil {
		log.Fatal("Database connection Failed:", err)
	}

	pgDB, err := db.DB()

	if err != nil {
		log.Fatal("Failed to get PG database:", err)
	}

	defer pgDB.Close()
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
	mux := router.New(
		authMiddleware.Authenticate,
		userHandler,
		categoryHandler,
	)
	handler := middleware.Logger(mux)
	log.Println("Server started on port: 8080")
	// add graceful shutdown
	log.Fatal(http.ListenAndServe(":8080", handler))
}
