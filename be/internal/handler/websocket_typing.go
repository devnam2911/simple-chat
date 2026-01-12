package handler

import (
	"encoding/json"
	"log"
)

// handleTypingStart xử lý khi user bắt đầu typing
func (h *RoomHub) handleTypingStart(client *AuthClient, roomID string) {
	// Set typing state
	h.typingManager.SetTyping(client.userID, client.username, roomID)

	// Broadcast typing event
	typingEvent := TypingEvent{
		Type:     "typing_start",
		UserID:   client.userID.Hex(),
		Username: client.username,
		RoomID:   roomID,
	}

	broadcastMsg := BroadcastMessage{
		Type:    "typing_start", // Đổi từ "typing" thành "typing_start"
		Message: typingEvent,
		RoomID:  roomID,
	}

	data, err := json.Marshal(broadcastMsg)
	if err != nil {
		log.Printf("Error marshaling typing event: %v", err)
		return
	}

	if roomID != "" {
		// Broadcast to room (except sender)
		h.BroadcastToRoom(roomID, data, client)
	} else {
		// Broadcast to general chat (except sender)
		h.broadcastExcept(data, client)
	}
}

// handleTypingStop xử lý khi user ngừng typing
func (h *RoomHub) handleTypingStop(client *AuthClient, roomID string) {
	// Remove typing state
	h.typingManager.StopTyping(client.userID, roomID)

	// Broadcast typing stop event
	typingEvent := TypingEvent{
		Type:     "typing_stop",
		UserID:   client.userID.Hex(),
		Username: client.username,
		RoomID:   roomID,
	}

	broadcastMsg := BroadcastMessage{
		Type:    "typing_stop", // Đổi từ "typing" thành "typing_stop"
		Message: typingEvent,
		RoomID:  roomID,
	}

	data, err := json.Marshal(broadcastMsg)
	if err != nil {
		log.Printf("Error marshaling typing stop event: %v", err)
		return
	}

	if roomID != "" {
		// Broadcast to room (except sender)
		h.BroadcastToRoom(roomID, data, client)
	} else {
		// Broadcast to general chat (except sender)
		h.broadcastExcept(data, client)
	}
}

// broadcastExcept broadcast message đến tất cả clients trừ sender
func (h *RoomHub) broadcastExcept(message []byte, except *AuthClient) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		if except != nil && client == except {
			continue
		}

		select {
		case client.send <- message:
		default:
			// Client buffer full
			close(client.send)
			delete(h.clients, client)
			delete(h.userClients, client.userID.Hex())
		}
	}
}

// CleanupTypingStates định kỳ cleanup expired typing states
func (h *RoomHub) CleanupTypingStates() {
	h.typingManager.CleanupExpired()
}
