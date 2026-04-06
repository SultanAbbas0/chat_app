package main

import (
	"log"
	"net/http"

	"github.com/SultanAbbas0/chat-app/internal/domain"
	"github.com/SultanAbbas0/chat-app/internal/infrastructure/database"
	"github.com/SultanAbbas0/chat-app/internal/interface/http/handler"
	"github.com/SultanAbbas0/chat-app/internal/security"
	"github.com/SultanAbbas0/chat-app/internal/usecase"
	"github.com/SultanAbbas0/chat-app/internal/usecase/auth"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	db.SetupJoinTable(&domain.User{}, "Conversations", &domain.ConversationUser{})
	db.AutoMigrate(&domain.User{}, &domain.Profile{}, &domain.Conversation{}, &domain.ConversationUser{}, &domain.Message{})

	privateKey, err := security.GetOrCreateKey("ec_private.pem")
	if err != nil {
		log.Fatalf("Failed to load ECDSA key: %v", err)
	}

	userRepo := database.NewUserRepository(db)
	authUseCase := auth.NewAuthUseCase(userRepo, privateKey)
	authHandler := handler.NewAuthHandler(authUseCase)
	profileRepo := database.NewProfileRepository(db)
	profileUseCase := usecase.NewProfileUseCase(profileRepo)
	profileHandler := handler.NewProfileHandler(profileUseCase)

	mux := http.NewServeMux()

	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/signup", authHandler.Signup)
	mux.HandleFunc("/profile/get", profileHandler.GetProfile)
	mux.HandleFunc("/profile/update", profileHandler.UpdateProfile)

	http.ListenAndServe(":8080", mux)

}
