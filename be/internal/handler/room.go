package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"chat-backend/internal/model"
	"chat-backend/internal/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RoomHandler xử lý các requests liên quan đến rooms
type RoomHandler struct {
	roomRepo    *repository.RoomRepository
	messageRepo *repository.MessageRepository
}

// NewRoomHandler tạo room handler mới
func NewRoomHandler(roomRepo *repository.RoomRepository, messageRepo *repository.MessageRepository) *RoomHandler {
	return &RoomHandler{
		roomRepo:    roomRepo,
		messageRepo: messageRepo,
	}
}

// CreateRoomRequest body cho create room endpoint
type CreateRoomRequest struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Type        model.RoomType   `json:"type"` // public, private, direct
}

// JoinRoomRequest body cho join room endpoint
type JoinRoomRequest struct {
	RoomID string `json:"roomId"`
}

// CreateRoom tạo room mới
func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	// Lấy user ID từ context (được set bởi middleware)
	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	var req CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Validate
	if req.Name == "" {
		sendError(w, http.StatusBadRequest, "validation_error", "Room name is required")
		return
	}

	// Default type là public
	if req.Type == "" {
		req.Type = model.RoomTypePublic
	}

	// Tạo room
	room := model.NewRoom(req.Name, req.Description, req.Type, userID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.roomRepo.Create(ctx, room); err != nil {
		if err == repository.ErrRoomAlreadyExists {
			sendError(w, http.StatusConflict, "room_exists", "Room name already exists")
			return
		}
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to create room")
		return
	}

	sendJSON(w, http.StatusCreated, room.ToPublic())
}

// GetRooms lấy danh sách rooms (public rooms hoặc rooms user joined)
func (h *RoomHandler) GetRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET method is allowed")
		return
	}

	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Lấy rooms user đã join
	rooms, err := h.roomRepo.GetUserRooms(ctx, userID)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to get rooms")
		return
	}

	// Convert sang public format
	publicRooms := make([]*model.PublicRoom, len(rooms))
	for i, room := range rooms {
		publicRooms[i] = room.ToPublic()
	}

	sendJSON(w, http.StatusOK, publicRooms)
}

// GetPublicRooms lấy danh sách public rooms
func (h *RoomHandler) GetPublicRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET method is allowed")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rooms, err := h.roomRepo.GetPublicRooms(ctx, 50)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to get public rooms")
		return
	}

	// Convert sang public format
	publicRooms := make([]*model.PublicRoom, len(rooms))
	for i, room := range rooms {
		publicRooms[i] = room.ToPublic()
	}

	sendJSON(w, http.StatusOK, publicRooms)
}

// GetRoom lấy thông tin chi tiết của room
func (h *RoomHandler) GetRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET method is allowed")
		return
	}

	roomIDStr := r.URL.Query().Get("id")
	if roomIDStr == "" {
		sendError(w, http.StatusBadRequest, "missing_param", "Room ID is required")
		return
	}

	roomID, err := primitive.ObjectIDFromHex(roomIDStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid_param", "Invalid room ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	room, err := h.roomRepo.FindByID(ctx, roomID)
	if err != nil {
		if err == repository.ErrRoomNotFound {
			sendError(w, http.StatusNotFound, "room_not_found", "Room not found")
			return
		}
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to get room")
		return
	}

	sendJSON(w, http.StatusOK, room.ToPublic())
}

// JoinRoom join vào room
func (h *RoomHandler) JoinRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	var req JoinRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	roomID, err := primitive.ObjectIDFromHex(req.RoomID)
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid_param", "Invalid room ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Kiểm tra room tồn tại
	room, err := h.roomRepo.FindByID(ctx, roomID)
	if err != nil {
		if err == repository.ErrRoomNotFound {
			sendError(w, http.StatusNotFound, "room_not_found", "Room not found")
			return
		}
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to find room")
		return
	}

	// Kiểm tra room type (private room cần invite)
	if room.Type == model.RoomTypePrivate && !room.IsMember(userID) {
		sendError(w, http.StatusForbidden, "forbidden", "This room is private")
		return
	}

	// Add member
	if err := h.roomRepo.AddMember(ctx, roomID, userID); err != nil {
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to join room")
		return
	}

	sendJSON(w, http.StatusOK, map[string]string{"message": "Joined room successfully"})
}

// LeaveRoom rời khỏi room
func (h *RoomHandler) LeaveRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	var req JoinRoomRequest // Reuse same structure
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	roomID, err := primitive.ObjectIDFromHex(req.RoomID)
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid_param", "Invalid room ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Remove member
	if err := h.roomRepo.RemoveMember(ctx, roomID, userID); err != nil {
		if err == repository.ErrNotRoomOwner {
			sendError(w, http.StatusForbidden, "forbidden", "Owner cannot leave room")
			return
		}
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to leave room")
		return
	}

	sendJSON(w, http.StatusOK, map[string]string{"message": "Left room successfully"})
}

// DeleteRoom xóa room (chỉ owner)
func (h *RoomHandler) DeleteRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only DELETE method is allowed")
		return
	}

	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	roomIDStr := r.URL.Query().Get("id")
	if roomIDStr == "" {
		sendError(w, http.StatusBadRequest, "missing_param", "Room ID is required")
		return
	}

	roomID, err := primitive.ObjectIDFromHex(roomIDStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid_param", "Invalid room ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Kiểm tra owner
	room, err := h.roomRepo.FindByID(ctx, roomID)
	if err != nil {
		if err == repository.ErrRoomNotFound {
			sendError(w, http.StatusNotFound, "room_not_found", "Room not found")
			return
		}
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to find room")
		return
	}

	if !room.IsOwner(userID) {
		sendError(w, http.StatusForbidden, "forbidden", "Only owner can delete room")
		return
	}

	// Xóa tất cả messages của room
	if err := h.messageRepo.DeleteByRoom(ctx, roomID); err != nil {
		// Log error nhưng tiếp tục xóa room
	}

	// Xóa room
	if err := h.roomRepo.Delete(ctx, roomID); err != nil {
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to delete room")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetRoomMessages lấy tin nhắn của room
func (h *RoomHandler) GetRoomMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET method is allowed")
		return
	}

	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	roomIDStr := r.URL.Query().Get("roomId")
	if roomIDStr == "" {
		sendError(w, http.StatusBadRequest, "missing_param", "Room ID is required")
		return
	}

	roomID, err := primitive.ObjectIDFromHex(roomIDStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid_param", "Invalid room ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Kiểm tra user có phải member không
	room, err := h.roomRepo.FindByID(ctx, roomID)
	if err != nil {
		if err == repository.ErrRoomNotFound {
			sendError(w, http.StatusNotFound, "room_not_found", "Room not found")
			return
		}
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to find room")
		return
	}

	if !room.IsMember(userID) {
		sendError(w, http.StatusForbidden, "forbidden", "Not a member of this room")
		return
	}

	// Lấy messages
	messages, err := h.messageRepo.GetRecentByRoom(ctx, roomID, 50)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to get messages")
		return
	}

	sendJSON(w, http.StatusOK, messages)
}

// Helper functions
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, errorCode, message string) {
	sendJSON(w, status, ErrorResponse{
		Error:   errorCode,
		Message: message,
	})
}
