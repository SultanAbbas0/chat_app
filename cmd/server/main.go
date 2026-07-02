package main

import (
	"log"
	"net/http"

	"github.com/SultanAbbas0/chat-app/internal/domain"
	"github.com/SultanAbbas0/chat-app/internal/infrastructure/database"
	"github.com/SultanAbbas0/chat-app/internal/infrastructure/jwt"
	"github.com/SultanAbbas0/chat-app/internal/interface/http/handler"
	middleware "github.com/SultanAbbas0/chat-app/internal/interface/http/middlware"
	"github.com/SultanAbbas0/chat-app/internal/interface/ws"
	"github.com/SultanAbbas0/chat-app/internal/security"
	"github.com/SultanAbbas0/chat-app/internal/usecase"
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
	db.AutoMigrate(&domain.User{}, &domain.Profile{}, &domain.Conversation{}, &domain.ConversationUser{}, &domain.Message{}, &domain.FriendshipRequest{})

	// Load or create ECDSA private key for JWT signing
	privateKey, err := security.GetOrCreateKey("ec_private.pem")
	if err != nil {
		log.Fatalf("Failed to load ECDSA key: %v", err)
	}
	pubKey := &privateKey.PublicKey

	// dependency injection
	chatService := usecase.NewChatService()
	go chatService.Run()
	userRepo := database.NewUserRepository(db)
	authUseCase := usecase.NewAuthUseCase(userRepo, privateKey)
	authHandler := handler.NewAuthHandler(authUseCase)
	messageRepo := database.NewMessageRepository(db)
	messageUseCase := usecase.NewMessageUseCase(*messageRepo)
	messageHandler := handler.NewMessageHandler(*messageUseCase, chatService)
	conversationRepo := database.NewConversationRepository(db)
	convoUseCase := usecase.NewConversationsUseCase(conversationRepo)
	convoHandler := handler.NewConversationsHandler(*convoUseCase)
	profileRepo := database.NewProfileRepository(db)
	profileUseCase := usecase.NewProfileUseCase(profileRepo)
	profileHandler := handler.NewProfileHandler(profileUseCase)
	friendShipRepo := database.NewFriendshipsRepository(db)
	friendshipUseCase := usecase.NewFriendshipUseCase(db, friendShipRepo, conversationRepo)
	friendshipHandler := handler.NewFriendshipHandler(friendshipUseCase)
	ws_handler := ws.NewHandler(chatService)

	// middleware for JWT authentication and login/signup protection
	tokenSvc := jwt.New(pubKey)
	jwtMW := middleware.CookieJWTAuth(tokenSvc)
	jwtMWLoginSignup := middleware.CookieJWTLoginSignup(tokenSvc)

	// HTTP routes
	// TODO : change api names to be more RESTful
	mux := http.NewServeMux()
	mux.Handle("/api/change-conversation-title", jwtMW(http.HandlerFunc(convoHandler.ChangeConversationTitle)))
	mux.Handle("/api/login", jwtMWLoginSignup(http.HandlerFunc(authHandler.Login)))
	mux.Handle("/api/signup", jwtMWLoginSignup(http.HandlerFunc(authHandler.Signup)))
	mux.Handle("/api/get-conversation-id", jwtMW(http.HandlerFunc(convoHandler.GetPrivateConversationID)))
	mux.HandleFunc("/api/logout", authHandler.Logout)
	mux.Handle("/api/add-friend", jwtMW(http.HandlerFunc(friendshipHandler.AddFriend)))
	mux.Handle("/api/send-message", jwtMW(http.HandlerFunc(messageHandler.CreateMessage)))
	mux.Handle("/api/get-messages", jwtMW(http.HandlerFunc(messageHandler.GetMessages)))
	mux.Handle("/api/profile/get", jwtMW(http.HandlerFunc(profileHandler.GetProfile)))
	mux.Handle("/api/profile/update", jwtMW(http.HandlerFunc(profileHandler.UpdateProfile)))
	mux.Handle("/api/ws", jwtMW(ws_handler))
	mux.Handle("/api/me", jwtMW(http.HandlerFunc(authHandler.Me)))
	mux.Handle("/api/search-profiles", jwtMW(http.HandlerFunc(profileHandler.GetProfilesBySearch)))
	mux.Handle("/api/incoming-requests", jwtMW(http.HandlerFunc(friendshipHandler.GetIncomingRequests)))
	mux.Handle("/api/accept-friend-request", jwtMW(http.HandlerFunc(friendshipHandler.AcceptFriendRequest)))
	mux.Handle("/api/reject-friend-request", jwtMW(http.HandlerFunc(friendshipHandler.RejectFriendRequest)))
	mux.Handle("/api/friends", jwtMW(http.HandlerFunc(friendshipHandler.GetFriends)))
	mux.Handle("/api/remove-friend", jwtMW(http.HandlerFunc(friendshipHandler.RemoveFriend)))
	http.ListenAndServe(":8080", mux)

}
