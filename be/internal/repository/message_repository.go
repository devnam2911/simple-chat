package repository

import (
	"context"

	"chat-backend/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MessageRepository quản lý các thao tác với tin nhắn trong database
type MessageRepository struct {
	collection *mongo.Collection
}

// NewMessageRepository tạo repository mới
func NewMessageRepository(db *mongo.Database) *MessageRepository {
	return &MessageRepository{
		collection: db.Collection("messages"),
	}
}

// Save lưu tin nhắn vào database
func (r *MessageRepository) Save(ctx context.Context, message *model.Message) error {
	_, err := r.collection.InsertOne(ctx, message)
	return err
}

// GetRecent lấy các tin nhắn gần đây (50 tin nhắn mới nhất) - general chat
func (r *MessageRepository) GetRecent(ctx context.Context, limit int64) ([]*model.Message, error) {
	// Chỉ lấy tin nhắn không thuộc room nào (general chat)
	filter := bson.M{"room_id": nil}
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(limit)

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []*model.Message
	if err = cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	// Đảo ngược thứ tự để tin nhắn cũ nhất ở đầu
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// GetRecentByRoom lấy tin nhắn gần đây của một room
func (r *MessageRepository) GetRecentByRoom(ctx context.Context, roomID primitive.ObjectID, limit int64) ([]*model.Message, error) {
	filter := bson.M{"room_id": roomID}
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(limit)

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []*model.Message
	if err = cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	// Đảo ngược thứ tự để tin nhắn cũ nhất ở đầu
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// DeleteByRoom xóa tất cả tin nhắn của room
func (r *MessageRepository) DeleteByRoom(ctx context.Context, roomID primitive.ObjectID) error {
	_, err := r.collection.DeleteMany(ctx, bson.M{"room_id": roomID})
	return err
}
