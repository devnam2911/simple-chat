package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"chat-backend/internal/handler"
	"chat-backend/internal/middleware"
	"chat-backend/internal/repository"
	"chat-backend/internal/service"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Lấy cấu hình từ environment variables
	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	port := getEnv("PORT", "8080")
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")

	// Kết nối MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal("Error connecting to MongoDB:", err)
	}
	defer client.Disconnect(ctx)

	// Ping để kiểm tra kết nối
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("Error pinging MongoDB:", err)
	}
	log.Println("Connected to MongoDB successfully")

	// Khởi tạo database và repositories
	db := client.Database("chatdb")
	messageRepo := repository.NewMessageRepository(db)
	userRepo := repository.NewUserRepository(db)
	roomRepo := repository.NewRoomRepository(db)

	// Khởi tạo services
	jwtService := service.NewJWTService(
		jwtSecret,
		15*time.Minute,  // Access token expires in 15 minutes
		7*24*time.Hour,  // Refresh token expires in 7 days
	)

	// Khởi tạo handlers
	authHandler := handler.NewAuthHandler(userRepo, jwtService)
	roomHandler := handler.NewRoomHandler(roomRepo, messageRepo)
	fileHandler := handler.NewFileHandler("./uploads")
	authHub := handler.NewAuthHub(messageRepo, userRepo, jwtService)
	roomHub := handler.NewRoomHub(messageRepo, userRepo, roomRepo, jwtService)

	// Khởi tạo middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtService)

	// Chạy WebSocket hubs
	go authHub.Run()
	go roomHub.Run()

	// Cấu hình HTTP routes
	
	// Public routes
	http.HandleFunc("/health", middleware.CORS(handleHealth))
	http.HandleFunc("/api/auth/register", middleware.CORS(authHandler.Register))
	http.HandleFunc("/api/auth/login", middleware.CORS(authHandler.Login))
	http.HandleFunc("/api/auth/refresh", middleware.CORS(authHandler.RefreshToken))

	// Protected routes - Auth
	http.HandleFunc("/api/auth/me", middleware.CORS(authMiddleware.Authenticate(authHandler.GetMe)))
	http.HandleFunc("/api/auth/logout", middleware.CORS(authMiddleware.Authenticate(authHandler.Logout)))
	
	// Protected routes - Rooms
	http.HandleFunc("/api/rooms", middleware.CORS(authMiddleware.Authenticate(roomHandler.GetRooms)))
	http.HandleFunc("/api/rooms/public", middleware.CORS(authMiddleware.Authenticate(roomHandler.GetPublicRooms)))
	http.HandleFunc("/api/rooms/create", middleware.CORS(authMiddleware.Authenticate(roomHandler.CreateRoom)))
	http.HandleFunc("/api/rooms/join", middleware.CORS(authMiddleware.Authenticate(roomHandler.JoinRoom)))
	http.HandleFunc("/api/rooms/leave", middleware.CORS(authMiddleware.Authenticate(roomHandler.LeaveRoom)))
	http.HandleFunc("/api/rooms/detail", middleware.CORS(authMiddleware.Authenticate(roomHandler.GetRoom)))
	http.HandleFunc("/api/rooms/delete", middleware.CORS(authMiddleware.Authenticate(roomHandler.DeleteRoom)))
	http.HandleFunc("/api/rooms/messages", middleware.CORS(authMiddleware.Authenticate(roomHandler.GetRoomMessages)))

	// Protected routes - File Upload
	http.HandleFunc("/api/upload", middleware.CORS(authMiddleware.Authenticate(fileHandler.UploadFile)))
	
	// Serve uploaded files
	http.HandleFunc("/uploads/", fileHandler.ServeFile)
	
	// WebSocket route (xác thực qua token trong query param)
	http.HandleFunc("/ws", roomHub.HandleAuthWebSocket)

	// Legacy endpoint (giữ lại old hub cho backward compatibility nếu cần)
	oldHub := handler.NewHub(messageRepo)
	go oldHub.Run()
	http.HandleFunc("/ws-legacy", oldHub.HandleWebSocket)
	http.HandleFunc("/api/messages", middleware.CORS(oldHub.HandleGetMessages))

	// Khởi chạy server
	addr := ":" + port
	log.Printf("Server starting on %s", addr)
	log.Printf("Environment: JWT_SECRET=%s...", jwtSecret[:10])
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("Error starting server:", err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
