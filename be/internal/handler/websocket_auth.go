package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"chat-backend/internal/model"
	"chat-backend/internal/repository"
	"chat-backend/internal/service"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuthClient đại diện cho một WebSocket connection với authentication
type AuthClient struct {
	userID   primitive.ObjectID
	username string
	conn     *websocket.Conn
	send     chan []byte
	hub      *AuthHub
}

// AuthHub quản lý tất cả authenticated WebSocket connections
type AuthHub struct {
	clients     map[*AuthClient]bool
	userClients map[string]*AuthClient // Map userID -> client
	broadcast   chan []byte
	register    chan *AuthClient
	unregister  chan *AuthClient
	mu          sync.RWMutex
	messageRepo *repository.MessageRepository
	userRepo    *repository.UserRepository
	jwtService  *service.JWTService
}

// NewAuthHub tạo AuthHub mới
func NewAuthHub(messageRepo *repository.MessageRepository, userRepo *repository.UserRepository, jwtService *service.JWTService) *AuthHub {
	return &AuthHub{
		clients:     make(map[*AuthClient]bool),
		userClients: make(map[string]*AuthClient),
		broadcast:   make(chan []byte),
		register:    make(chan *AuthClient),
		unregister:  make(chan *AuthClient),
		messageRepo: messageRepo,
		userRepo:    userRepo,
		jwtService:  jwtService,
	}
}

// Run khởi chạy AuthHub để xử lý các events
func (h *AuthHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.userClients[client.userID.Hex()] = client
			h.mu.Unlock()
			log.Printf("Client connected: %s (Total: %d)", client.username, len(h.clients))

			// Cập nhật user status sang online
			go h.updateUserStatus(client.userID, "online")

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.userClients, client.userID.Hex())
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("Client disconnected: %s (Total: %d)", client.username, len(h.clients))

			// Cập nhật user status sang offline
			go h.updateUserStatus(client.userID, "offline")

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
					delete(h.userClients, client.userID.Hex())
				}
			}
			h.mu.RUnlock()
		}
	}
}

// HandleAuthWebSocket xử lý authenticated WebSocket connection
func (h *AuthHub) HandleAuthWebSocket(w http.ResponseWriter, r *http.Request) {
	// Lấy token từ query parameter
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "Missing authentication token", http.StatusUnauthorized)
		return
	}

	// Validate token
	claims, err := h.jwtService.ValidateToken(token)
	if err != nil {
		log.Printf("Invalid token: %v", err)
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	// Parse user ID
	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusUnauthorized)
		return
	}

	// Upgrade connection
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading connection: %v", err)
		return
	}

	client := &AuthClient{
		userID:   userID,
		username: claims.Username,
		conn:     conn,
		send:     make(chan []byte, 256),
		hub:      h,
	}

	h.register <- client

	// Gửi lịch sử tin nhắn cho client mới
	go h.sendHistory(client)

	// Khởi chạy goroutines để đọc và ghi
	go client.writePump()
	go client.readPump()
}

// sendHistory gửi lịch sử tin nhắn cho client mới kết nối
func (h *AuthHub) sendHistory(client *AuthClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	messages, err := h.messageRepo.GetRecent(ctx, 50)
	if err != nil {
		log.Printf("Error fetching message history: %v", err)
		return
	}

	for _, msg := range messages {
		// Wrap message trong BroadcastMessage format
		broadcastMsg := BroadcastMessage{
			Type:    "message",
			Message: msg,
		}
		data, err := json.Marshal(broadcastMsg)
		if err != nil {
			continue
		}
		client.send <- data
	}
}

// updateUserStatus cập nhật trạng thái user
func (h *AuthHub) updateUserStatus(userID primitive.ObjectID, status string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.userRepo.UpdateStatus(ctx, userID, status); err != nil {
		log.Printf("Error updating user status: %v", err)
	}
}

// readPump đọc tin nhắn từ WebSocket connection
func (c *AuthClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Error reading message: %v", err)
			}
			break
		}

		// Parse tin nhắn với type field và attachments
		var msgData struct {
			Type        string `json:"type"`
			Content     string `json:"content"`
			RoomID      string `json:"roomId,omitempty"`
			Attachments []struct {
				FileID   string `json:"fileId"`
				Filename string `json:"filename"`
				FileType string `json:"fileType"`
				FileSize int64  `json:"fileSize"`
				URL      string `json:"url"`
			} `json:"attachments,omitempty"`
		}
		if err := json.Unmarshal(data, &msgData); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		// Handle typing events - KHÔNG tạo message
		if msgData.Type == "typing_start" || msgData.Type == "typing_stop" {
			log.Printf("Typing event received: %s from %s", msgData.Type, c.username)
			// Broadcast typing event
			typingEvent := map[string]string{
				"type":     msgData.Type,
				"username": c.username,
				"userId":   c.userID.Hex(),
				"roomId":   msgData.RoomID,
			}
			broadcastMsg := BroadcastMessage{
				Type:    msgData.Type,
				Message: typingEvent,
				RoomID:  msgData.RoomID,
			}
			eventData, _ := json.Marshal(broadcastMsg)
			// Broadcast to all except sender
			c.hub.mu.RLock()
			for client := range c.hub.clients {
				if client != c {
					select {
					case client.send <- eventData:
					default:
						close(client.send)
						delete(c.hub.clients, client)
					}
				}
			}
			c.hub.mu.RUnlock()
			continue // Skip message processing
		}

		// Handle regular messages - chỉ khi type là "message" hoặc không có type
		if msgData.Type != "" && msgData.Type != "message" {
			log.Printf("Unknown message type: %s", msgData.Type)
			continue
		}

		// Validate: phải có content HOẶC attachments
		hasContent := msgData.Content != ""
		hasAttachments := len(msgData.Attachments) > 0
		if !hasContent && !hasAttachments {
			log.Printf("Empty message content and no attachments, skipping")
			continue
		}

		// Convert attachments to model type
		var attachments []model.FileAttachment
		for _, a := range msgData.Attachments {
			attachments = append(attachments, model.FileAttachment{
				FileID:   a.FileID,
				Filename: a.Filename,
				FileType: a.FileType,
				FileSize: a.FileSize,
				URL:      a.URL,
			})
		}

		var msg *model.Message

		if msgData.RoomID != "" {
			// Room message with attachments
			roomID, err := primitive.ObjectIDFromHex(msgData.RoomID)
			if err != nil {
				log.Printf("Invalid room ID: %v", err)
				continue
			}
			msg = model.NewRoomMessageWithAttachment(roomID, c.userID, c.username, msgData.Content, attachments)
		} else {
			// General message with attachments
			msg = model.NewMessageWithAttachment(c.userID, c.username, msgData.Content, attachments)
		}

		// Lưu vào database
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := c.hub.messageRepo.Save(ctx, msg); err != nil {
			log.Printf("Error saving message: %v", err)
		}
		cancel()

		// Broadcast tin nhắn đến tất cả clients (wrap trong BroadcastMessage)
		broadcastMsg := BroadcastMessage{
			Type:    "message",
			Message: msg,
		}
		data, _ = json.Marshal(broadcastMsg)
		c.hub.broadcast <- data
	}
}

// writePump ghi tin nhắn đến WebSocket connection
func (c *AuthClient) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// GetOnlineUsers trả về danh sách users đang online
func (h *AuthHub) GetOnlineUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := make([]string, 0, len(h.clients))
	for client := range h.clients {
		users = append(users, client.username)
	}
	return users
}
