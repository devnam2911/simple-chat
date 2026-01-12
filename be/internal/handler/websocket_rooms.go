package handler

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"chat-backend/internal/model"
	"chat-backend/internal/repository"
	"chat-backend/internal/service"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RoomMessage là message structure từ client (có thể có roomID)
type RoomMessage struct {
	RoomID      string                 `json:"roomId,omitempty"` // Optional room ID
	Content     string                 `json:"content"`
	Type        string                 `json:"type,omitempty"` // "message", "typing_start", "typing_stop"
	Attachments []model.FileAttachment `json:"attachments,omitempty"`
}

// BroadcastMessage là message structure gửi đến clients
type BroadcastMessage struct {
	Type    string      `json:"type"` // "message", "user_joined", "user_left"
	Message interface{} `json:"message,omitempty"`
	RoomID  string      `json:"roomId,omitempty"`
}

// RoomHub extends AuthHub với room management
type RoomHub struct {
	*AuthHub
	roomRepo      *repository.RoomRepository
	roomClients   map[string]map[*AuthClient]bool // roomID -> clients
	typingManager *TypingManager
}

// NewRoomHub tạo RoomHub mới với room support
func NewRoomHub(
	messageRepo *repository.MessageRepository,
	userRepo *repository.UserRepository,
	roomRepo *repository.RoomRepository,
	jwtService *service.JWTService,
) *RoomHub {
	authHub := NewAuthHub(messageRepo, userRepo, jwtService)
	return &RoomHub{
		AuthHub:       authHub,
		roomRepo:      roomRepo,
		roomClients:   make(map[string]map[*AuthClient]bool),
		typingManager: NewTypingManager(5 * time.Minute), // 5 phút - safety net, typing_stop được gửi khi user bấm Send
	}
}

// JoinRoom client join vào một room
func (h *RoomHub) JoinRoom(client *AuthClient, roomID primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Kiểm tra room tồn tại
	room, err := h.roomRepo.FindByID(ctx, roomID)
	if err != nil {
		return err
	}

	// Kiểm tra user có phải member không
	if !room.IsMember(client.userID) {
		return repository.ErrNotRoomMember
	}

	roomIDStr := roomID.Hex()

	h.mu.Lock()
	if h.roomClients[roomIDStr] == nil {
		h.roomClients[roomIDStr] = make(map[*AuthClient]bool)
	}
	h.roomClients[roomIDStr][client] = true
	h.mu.Unlock()

	log.Printf("User %s joined room %s", client.username, roomIDStr)

	// Notify other users in room
	notification := BroadcastMessage{
		Type: "user_joined",
		Message: map[string]string{
			"username": client.username,
			"userId":   client.userID.Hex(),
		},
		RoomID: roomIDStr,
	}

	data, _ := json.Marshal(notification)
	h.BroadcastToRoom(roomIDStr, data, client)

	// Gửi lịch sử tin nhắn của room cho client
	go h.sendRoomHistory(client, roomID)

	return nil
}

// LeaveRoom client rời khỏi room
func (h *RoomHub) LeaveRoom(client *AuthClient, roomID string) {
	h.mu.Lock()
	if clients, ok := h.roomClients[roomID]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.roomClients, roomID)
		}
	}
	h.mu.Unlock()

	log.Printf("User %s left room %s", client.username, roomID)

	// Notify other users in room
	notification := BroadcastMessage{
		Type: "user_left",
		Message: map[string]string{
			"username": client.username,
			"userId":   client.userID.Hex(),
		},
		RoomID: roomID,
	}

	data, _ := json.Marshal(notification)
	h.BroadcastToRoom(roomID, data, nil)
}

// BroadcastToRoom broadcast message đến tất cả clients trong room
func (h *RoomHub) BroadcastToRoom(roomID string, message []byte, except *AuthClient) {
	h.mu.RLock()
	clients, ok := h.roomClients[roomID]
	h.mu.RUnlock()

	if !ok {
		return
	}

	for client := range clients {
		if except != nil && client == except {
			continue
		}

		select {
		case client.send <- message:
		default:
			// Client buffer full, close connection
			close(client.send)
			h.mu.Lock()
			delete(h.roomClients[roomID], client)
			delete(h.clients, client)
			delete(h.userClients, client.userID.Hex())
			h.mu.Unlock()
		}
	}
}

// sendRoomHistory gửi lịch sử tin nhắn của room
func (h *RoomHub) sendRoomHistory(client *AuthClient, roomID primitive.ObjectID) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	messages, err := h.messageRepo.GetRecentByRoom(ctx, roomID, 50)
	if err != nil {
		log.Printf("Error fetching room message history: %v", err)
		return
	}

	for _, msg := range messages {
		broadcastMsg := BroadcastMessage{
			Type:    "message",
			Message: msg,
			RoomID:  roomID.Hex(),
		}
		data, err := json.Marshal(broadcastMsg)
		if err != nil {
			continue
		}
		client.send <- data
	}
}

// HandleRoomMessage xử lý message có room ID và typing events
func (h *RoomHub) HandleRoomMessage(client *AuthClient, roomMsg *RoomMessage) {
	// Handle typing events
	if roomMsg.Type == "typing_start" {
		h.handleTypingStart(client, roomMsg.RoomID)
		return
	}

	if roomMsg.Type == "typing_stop" {
		h.handleTypingStop(client, roomMsg.RoomID)
		return
	}

	// Handle regular message
	var msg *model.Message

	if roomMsg.RoomID != "" {
		// Room message
		roomID, err := primitive.ObjectIDFromHex(roomMsg.RoomID)
		if err != nil {
			log.Printf("Invalid room ID: %v", err)
			return
		}

		// Kiểm tra user có trong room không
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		room, err := h.roomRepo.FindByID(ctx, roomID)
		cancel()

		if err != nil || !room.IsMember(client.userID) {
			log.Printf("User %s not member of room %s", client.username, roomMsg.RoomID)
			return
		}

		msg = model.NewRoomMessage(roomID, client.userID, client.username, roomMsg.Content)
		msg.Attachments = roomMsg.Attachments

		// Lưu vào database
		ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
		if err := h.messageRepo.Save(ctx2, msg); err != nil {
			log.Printf("Error saving room message: %v", err)
		}
		cancel2()

		// Broadcast đến room
		broadcastMsg := BroadcastMessage{
			Type:    "message",
			Message: msg,
			RoomID:  roomMsg.RoomID,
		}
		data, _ := json.Marshal(broadcastMsg)
		h.BroadcastToRoom(roomMsg.RoomID, data, nil)

	} else {
		// General chat message (no room)
		msg = model.NewMessage(client.userID, client.username, roomMsg.Content)
		msg.Attachments = roomMsg.Attachments

		// Lưu vào database
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := h.messageRepo.Save(ctx, msg); err != nil {
			log.Printf("Error saving message: %v", err)
		}
		cancel()

		// Broadcast đến tất cả clients (general chat)
		broadcastMsg := BroadcastMessage{
			Type:    "message",
			Message: msg,
		}
		data, _ := json.Marshal(broadcastMsg)
		h.broadcast <- data
	}
}

// GetRoomClients trả về số lượng clients trong room
func (h *RoomHub) GetRoomClients(roomID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if clients, ok := h.roomClients[roomID]; ok {
		return len(clients)
	}
	return 0
}
