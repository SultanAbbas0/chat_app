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

// TODO: Refactoring
// TODO: Documentation

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	db.SetupJoinTable(&domain.User{}, "Conversations", &domain.ConversationUser{})
	// db.AutoMigrate(&domain.User{}, &domain.Profile{}, &domain.Conversation{}, &domain.ConversationUser{}, &domain.Message{}, &domain.FriendshipRequest{})

	privateKey, err := security.GetOrCreateKey("ec_private.pem")
	if err != nil {
		log.Fatalf("Failed to load ECDSA key: %v", err)
	}
	pubKey := &privateKey.PublicKey

	userRepo := database.NewUserRepository(db)
	authUseCase := usecase.NewAuthUseCase(userRepo, privateKey)
	authHandler := handler.NewAuthHandler(authUseCase)
	messageRepo := database.NewMessageRepository(db)
	messageUseCase := usecase.NewMessageUseCase(*messageRepo)
	messageHandler := handler.NewMessageHandler(*messageUseCase)
	convoRepo := database.NewConversationRepository(db)
	convoUseCase := usecase.NewConversationsUseCase(convoRepo)
	convoHandler := handler.NewConversationsHandler(*convoUseCase)
	profileRepo := database.NewProfileRepository(db)
	profileUseCase := usecase.NewProfileUseCase(profileRepo)
	profileHandler := handler.NewProfileHandler(profileUseCase)
	friendShipRepo := database.NewFriendshipsRepository(db)
	conversationRepo := database.NewConversationRepository(db)
	friendshipUseCase := usecase.NewFriendshipUseCase(db, friendShipRepo, conversationRepo)
	friendshipHandler := handler.NewFriendshipHandler(friendshipUseCase)
	chatService := usecase.NewChatService()
	go chatService.Run()
	ws_handler := ws.NewHandler(chatService)

	mux := http.NewServeMux()
	tokenSvc := jwt.New(pubKey)
	jwtMW := middleware.CookieJWTAuth(tokenSvc)
	jwtMWLoginSignup := middleware.CookieJWTLoginSignup(tokenSvc)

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

	// // Serve ChatService test UI
	// mux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// 	// Try to find test-ui.html in project root
	// 	testUIPath := "test-ui.html"
	// 	if _, err := os.Stat(testUIPath); os.IsNotExist(err) {
	// 		// If not found in current dir, try going up directories
	// 		for i := 0; i < 3; i++ {
	// 			testUIPath = filepath.Join(strings.Repeat("../", i), "test-ui.html")
	// 			if _, err := os.Stat(testUIPath); err == nil {
	// 				break
	// 			}
	// 		}
	// 	}

	// 	data, err := os.ReadFile(testUIPath)
	// 	if err != nil {
	// 		w.WriteHeader(http.StatusNotFound)
	// 		w.Write([]byte("test-ui.html not found"))
	// 		return
	// 	}
	// 	w.Write(data)
	// })

	http.ListenAndServe(":8080", mux)

}
