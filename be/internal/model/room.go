package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RoomType định nghĩa loại phòng
type RoomType string

const (
	RoomTypePublic  RoomType = "public"  // Phòng công khai, ai cũng join được
	RoomTypePrivate RoomType = "private" // Phòng riêng tư, cần mời
	RoomTypeDirect  RoomType = "direct"  // Direct message 1-1
)

// Room đại diện cho một phòng chat
type Room struct {
	ID          primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name        string               `bson:"name" json:"name"`
	Description string               `bson:"description,omitempty" json:"description,omitempty"`
	Type        RoomType             `bson:"type" json:"type"`
	OwnerID     primitive.ObjectID   `bson:"owner_id" json:"ownerId"`
	Members     []primitive.ObjectID `bson:"members" json:"members"`
	CreatedAt   time.Time            `bson:"created_at" json:"createdAt"`
	UpdatedAt   time.Time            `bson:"updated_at" json:"updatedAt"`
}

// NewRoom tạo room mới
func NewRoom(name, description string, roomType RoomType, ownerID primitive.ObjectID) *Room {
	now := time.Now()
	return &Room{
		Name:        name,
		Description: description,
		Type:        roomType,
		OwnerID:     ownerID,
		Members:     []primitive.ObjectID{ownerID}, // Owner tự động là member
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// IsMember kiểm tra user có phải member của room không
func (r *Room) IsMember(userID primitive.ObjectID) bool {
	for _, memberID := range r.Members {
		if memberID == userID {
			return true
		}
	}
	return false
}

// IsOwner kiểm tra user có phải owner của room không
func (r *Room) IsOwner(userID primitive.ObjectID) bool {
	return r.OwnerID == userID
}

// AddMember thêm member vào room
func (r *Room) AddMember(userID primitive.ObjectID) bool {
	// Kiểm tra đã là member chưa
	if r.IsMember(userID) {
		return false
	}
	r.Members = append(r.Members, userID)
	r.UpdatedAt = time.Now()
	return true
}

// RemoveMember xóa member khỏi room
func (r *Room) RemoveMember(userID primitive.ObjectID) bool {
	// Owner không thể remove khỏi room
	if r.IsOwner(userID) {
		return false
	}

	for i, memberID := range r.Members {
		if memberID == userID {
			r.Members = append(r.Members[:i], r.Members[i+1:]...)
			r.UpdatedAt = time.Now()
			return true
		}
	}
	return false
}

// PublicRoom chứa thông tin public của room
type PublicRoom struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Type        RoomType  `json:"type"`
	OwnerID     string    `json:"ownerId"`
	MemberCount int       `json:"memberCount"`
	CreatedAt   time.Time `json:"createdAt"`
}

// ToPublic chuyển Room thành PublicRoom
func (r *Room) ToPublic() *PublicRoom {
	return &PublicRoom{
		ID:          r.ID.Hex(),
		Name:        r.Name,
		Description: r.Description,
		Type:        r.Type,
		OwnerID:     r.OwnerID.Hex(),
		MemberCount: len(r.Members),
		CreatedAt:   r.CreatedAt,
	}
}
