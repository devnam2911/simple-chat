package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// User đại diện cho một người dùng trong hệ thống
type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username     string             `bson:"username" json:"username"`
	Email        string             `bson:"email" json:"email"`
	PasswordHash string             `bson:"password_hash" json:"-"` // Không trả về trong JSON
	DisplayName  string             `bson:"display_name" json:"displayName"`
	Avatar       string             `bson:"avatar,omitempty" json:"avatar,omitempty"`
	Status       string             `bson:"status" json:"status"` // online, offline, away
	CreatedAt    time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updatedAt"`
	LastSeenAt   time.Time          `bson:"last_seen_at" json:"lastSeenAt"`
}

// NewUser tạo user mới với password đã hash
func NewUser(username, email, password, displayName string) (*User, error) {
	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	return &User{
		Username:     username,
		Email:        email,
		PasswordHash: hashedPassword,
		DisplayName:  displayName,
		Status:       "offline",
		CreatedAt:    now,
		UpdatedAt:    now,
		LastSeenAt:   now,
	}, nil
}

// CheckPassword kiểm tra password có đúng không
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// UpdateLastSeen cập nhật thời gian online cuối
func (u *User) UpdateLastSeen() {
	u.LastSeenAt = time.Now()
}

// SetStatus cập nhật trạng thái user
func (u *User) SetStatus(status string) {
	u.Status = status
	u.UpdatedAt = time.Now()
}

// hashPassword hash password bằng bcrypt
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// PublicUser chứa thông tin public của user (không có sensitive data)
type PublicUser struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	Avatar      string    `json:"avatar,omitempty"`
	Status      string    `json:"status"`
	LastSeenAt  time.Time `json:"lastSeenAt"`
}

// ToPublic chuyển User thành PublicUser
func (u *User) ToPublic() *PublicUser {
	return &PublicUser{
		ID:          u.ID.Hex(),
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Avatar:      u.Avatar,
		Status:      u.Status,
		LastSeenAt:  u.LastSeenAt,
	}
}
