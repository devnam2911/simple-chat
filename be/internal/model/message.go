package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// FileAttachment đại diện cho file đính kèm
type FileAttachment struct {
	FileID   string `bson:"file_id" json:"fileId"`
	Filename string `bson:"filename" json:"filename"`
	FileType string `bson:"file_type" json:"fileType"` // "image" or "file"
	FileSize int64  `bson:"file_size" json:"fileSize"`
	URL      string `bson:"url" json:"url"`
}

// Message đại diện cho một tin nhắn trong chat
type Message struct {
	ID          primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	RoomID      *primitive.ObjectID `bson:"room_id,omitempty" json:"roomId,omitempty"` // nil = general chat
	UserID      primitive.ObjectID  `bson:"user_id" json:"userId"`
	Username    string              `bson:"username" json:"username"`
	Content     string              `bson:"content" json:"content"`
	Attachments []FileAttachment    `bson:"attachments,omitempty" json:"attachments,omitempty"`
	Timestamp   time.Time           `bson:"timestamp" json:"timestamp"`
}

// NewMessage tạo một tin nhắn mới
func NewMessage(userID primitive.ObjectID, username, content string) *Message {
	return &Message{
		UserID:    userID,
		Username:  username,
		Content:   content,
		Timestamp: time.Now(),
	}
}

// NewRoomMessage tạo tin nhắn mới trong room
func NewRoomMessage(roomID, userID primitive.ObjectID, username, content string) *Message {
	return &Message{
		RoomID:      &roomID,
		UserID:      userID,
		Username:    username,
		Content:     content,
		Attachments: []FileAttachment{},
		Timestamp:   time.Now(),
	}
}

// NewMessageWithAttachment tạo tin nhắn mới có attachment
func NewMessageWithAttachment(userID primitive.ObjectID, username, content string, attachments []FileAttachment) *Message {
	return &Message{
		UserID:      userID,
		Username:    username,
		Content:     content,
		Attachments: attachments,
		Timestamp:   time.Now(),
	}
}

// NewRoomMessageWithAttachment tạo tin nhắn trong room có attachment
func NewRoomMessageWithAttachment(roomID, userID primitive.ObjectID, username, content string, attachments []FileAttachment) *Message {
	return &Message{
		RoomID:      &roomID,
		UserID:      userID,
		Username:    username,
		Content:     content,
		Attachments: attachments,
		Timestamp:   time.Now(),
	}
}
