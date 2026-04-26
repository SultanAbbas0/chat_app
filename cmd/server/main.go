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
	"github.com/SultanAbbas0/chat-app/internal/usecase/auth"
	"github.com/joho/godotenv"
)

// TODO: implement authentication and autherization in apis and change apis accoringly.
// TODO: Why when i get response it is expanded? (try profile get and see response)
// TODO: implement chat usecase with the converstaions from database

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
	pubKey := &privateKey.PublicKey

	userRepo := database.NewUserRepository(db)
	authUseCase := auth.NewAuthUseCase(userRepo, privateKey)
	authHandler := handler.NewAuthHandler(authUseCase)
	profileRepo := database.NewProfileRepository(db)
	profileUseCase := usecase.NewProfileUseCase(profileRepo)
	profileHandler := handler.NewProfileHandler(profileUseCase)
	chatService := usecase.NewChatService()
	go chatService.Run()
	ws_handler := ws.NewHandler(chatService)

	mux := http.NewServeMux()

	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/signup", authHandler.Signup)
	tokenSvc := jwt.New(pubKey)
	jwtMW := middleware.CookieJWTAuth(tokenSvc)
	mux.Handle("/profile/get", jwtMW(http.HandlerFunc(profileHandler.GetProfile)))
	mux.Handle("/profile/update", jwtMW(http.HandlerFunc(profileHandler.UpdateProfile)))
	mux.Handle("/ws", ws_handler)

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
