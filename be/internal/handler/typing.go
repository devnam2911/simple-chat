package handler

import (
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TypingUser đại diện cho user đang typing
type TypingUser struct {
	UserID   primitive.ObjectID
	Username string
	RoomID   string // Empty string = general chat
	LastTypingAt time.Time
}

// TypingManager quản lý typing states
type TypingManager struct {
	typingUsers map[string]*TypingUser // key: userID_roomID
	mu          sync.RWMutex
	timeout     time.Duration // Thời gian timeout cho typing
}

// NewTypingManager tạo TypingManager mới
func NewTypingManager(timeout time.Duration) *TypingManager {
	return &TypingManager{
		typingUsers: make(map[string]*TypingUser),
		timeout:     timeout,
	}
}

// SetTyping đánh dấu user đang typing
func (tm *TypingManager) SetTyping(userID primitive.ObjectID, username, roomID string) {
	key := tm.getKey(userID, roomID)
	
	tm.mu.Lock()
	tm.typingUsers[key] = &TypingUser{
		UserID:       userID,
		Username:     username,
		RoomID:       roomID,
		LastTypingAt: time.Now(),
	}
	tm.mu.Unlock()
}

// StopTyping đánh dấu user đã ngừng typing
func (tm *TypingManager) StopTyping(userID primitive.ObjectID, roomID string) {
	key := tm.getKey(userID, roomID)
	
	tm.mu.Lock()
	delete(tm.typingUsers, key)
	tm.mu.Unlock()
}

// GetTypingUsers lấy danh sách users đang typing trong room
func (tm *TypingManager) GetTypingUsers(roomID string) []string {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	var usernames []string
	now := time.Now()

	for key, typingUser := range tm.typingUsers {
		// Kiểm tra timeout
		if now.Sub(typingUser.LastTypingAt) > tm.timeout {
			// User đã ngừng typing (timeout)
			delete(tm.typingUsers, key)
			continue
		}

		// Chỉ lấy users trong room này
		if typingUser.RoomID == roomID {
			usernames = append(usernames, typingUser.Username)
		}
	}

	return usernames
}

// CleanupExpired xóa các typing states đã expired
func (tm *TypingManager) CleanupExpired() {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	now := time.Now()
	for key, typingUser := range tm.typingUsers {
		if now.Sub(typingUser.LastTypingAt) > tm.timeout {
			delete(tm.typingUsers, key)
		}
	}
}

// getKey tạo unique key cho user + room
func (tm *TypingManager) getKey(userID primitive.ObjectID, roomID string) string {
	return userID.Hex() + "_" + roomID
}

// TypingEvent là event structure cho typing
type TypingEvent struct {
	Type     string `json:"type"`     // "typing_start" hoặc "typing_stop"
	UserID   string `json:"userId"`
	Username string `json:"username"`
	RoomID   string `json:"roomId,omitempty"`
}

// TypingListEvent là danh sách users đang typing
type TypingListEvent struct {
	Type     string   `json:"type"` // "typing_list"
	Usernames []string `json:"usernames"`
	RoomID   string   `json:"roomId,omitempty"`
}
