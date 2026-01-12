package repository

import (
	"context"
	"errors"

	"chat-backend/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	ErrRoomNotFound      = errors.New("room not found")
	ErrRoomAlreadyExists = errors.New("room already exists")
	ErrNotRoomMember     = errors.New("not a member of this room")
	ErrNotRoomOwner      = errors.New("not the owner of this room")
)

// RoomRepository quản lý các thao tác với rooms trong database
type RoomRepository struct {
	collection *mongo.Collection
}

// NewRoomRepository tạo repository mới
func NewRoomRepository(db *mongo.Database) *RoomRepository {
	return &RoomRepository{
		collection: db.Collection("rooms"),
	}
}

// Create tạo room mới
func (r *RoomRepository) Create(ctx context.Context, room *model.Room) error {
	// Kiểm tra tên room đã tồn tại chưa (chỉ với public rooms)
	if room.Type == model.RoomTypePublic {
		exists, err := r.ExistsByName(ctx, room.Name)
		if err != nil {
			return err
		}
		if exists {
			return ErrRoomAlreadyExists
		}
	}

	result, err := r.collection.InsertOne(ctx, room)
	if err != nil {
		return err
	}

	room.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// FindByID tìm room theo ID
func (r *RoomRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Room, error) {
	var room model.Room
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&room)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	return &room, nil
}

// FindByName tìm room theo tên
func (r *RoomRepository) FindByName(ctx context.Context, name string) (*model.Room, error) {
	var room model.Room
	err := r.collection.FindOne(ctx, bson.M{"name": name}).Decode(&room)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	return &room, nil
}

// GetPublicRooms lấy danh sách public rooms
func (r *RoomRepository) GetPublicRooms(ctx context.Context, limit int64) ([]*model.Room, error) {
	filter := bson.M{"type": model.RoomTypePublic}
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(limit)

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var rooms []*model.Room
	if err = cursor.All(ctx, &rooms); err != nil {
		return nil, err
	}

	return rooms, nil
}

// GetUserRooms lấy danh sách rooms mà user là member
func (r *RoomRepository) GetUserRooms(ctx context.Context, userID primitive.ObjectID) ([]*model.Room, error) {
	filter := bson.M{"members": userID}
	opts := options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var rooms []*model.Room
	if err = cursor.All(ctx, &rooms); err != nil {
		return nil, err
	}

	return rooms, nil
}

// AddMember thêm user vào room
func (r *RoomRepository) AddMember(ctx context.Context, roomID, userID primitive.ObjectID) error {
	// Kiểm tra user đã là member chưa
	room, err := r.FindByID(ctx, roomID)
	if err != nil {
		return err
	}

	if room.IsMember(userID) {
		return nil // Đã là member rồi
	}

	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$push": bson.M{"members": userID},
		"$set":  bson.M{"updated_at": model.Room{}.UpdatedAt},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return ErrRoomNotFound
	}

	return nil
}

// RemoveMember xóa user khỏi room
func (r *RoomRepository) RemoveMember(ctx context.Context, roomID, userID primitive.ObjectID) error {
	room, err := r.FindByID(ctx, roomID)
	if err != nil {
		return err
	}

	// Owner không thể rời room
	if room.IsOwner(userID) {
		return ErrNotRoomOwner
	}

	filter := bson.M{"_id": roomID}
	update := bson.M{
		"$pull": bson.M{"members": userID},
		"$set":  bson.M{"updated_at": model.Room{}.UpdatedAt},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return ErrRoomNotFound
	}

	return nil
}

// Update cập nhật thông tin room
func (r *RoomRepository) Update(ctx context.Context, room *model.Room) error {
	filter := bson.M{"_id": room.ID}
	update := bson.M{
		"$set": bson.M{
			"name":        room.Name,
			"description": room.Description,
			"members":     room.Members,
			"updated_at":  room.UpdatedAt,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return ErrRoomNotFound
	}

	return nil
}

// Delete xóa room
func (r *RoomRepository) Delete(ctx context.Context, roomID primitive.ObjectID) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": roomID})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return ErrRoomNotFound
	}

	return nil
}

// ExistsByName kiểm tra tên room đã tồn tại chưa
func (r *RoomRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{
		"name": name,
		"type": model.RoomTypePublic,
	})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetRoomMemberCount lấy số lượng member trong room
func (r *RoomRepository) GetRoomMemberCount(ctx context.Context, roomID primitive.ObjectID) (int, error) {
	room, err := r.FindByID(ctx, roomID)
	if err != nil {
		return 0, err
	}
	return len(room.Members), nil
}
