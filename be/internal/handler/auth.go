package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"chat-backend/internal/model"
	"chat-backend/internal/repository"
	"chat-backend/internal/service"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuthHandler xử lý các requests liên quan đến authentication
type AuthHandler struct {
	userRepo   *repository.UserRepository
	jwtService *service.JWTService
}

// NewAuthHandler tạo auth handler mới
func NewAuthHandler(userRepo *repository.UserRepository, jwtService *service.JWTService) *AuthHandler {
	return &AuthHandler{
		userRepo:   userRepo,
		jwtService: jwtService,
	}
}

// RegisterRequest body cho register endpoint
type RegisterRequest struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

// LoginRequest body cho login endpoint
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// AuthResponse trả về sau khi login/register thành công
type AuthResponse struct {
	User         *model.PublicUser `json:"user"`
	AccessToken  string            `json:"accessToken"`
	RefreshToken string            `json:"refreshToken"`
}

// ErrorResponse trả về khi có lỗi
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Register xử lý đăng ký user mới
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// Chỉ chấp nhận POST
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Validate input
	if err := h.validateRegisterRequest(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	// Tạo user mới
	user, err := model.NewUser(req.Username, req.Email, req.Password, req.DisplayName)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "server_error", "Failed to create user")
		return
	}

	// Lưu vào database
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.userRepo.Create(ctx, user); err != nil {
		if err == repository.ErrUserAlreadyExists {
			h.sendError(w, http.StatusConflict, "user_exists", "Username or email already exists")
			return
		}
		h.sendError(w, http.StatusInternalServerError, "server_error", "Failed to save user")
		return
	}

	// Generate tokens
	accessToken, err := h.jwtService.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "server_error", "Failed to generate token")
		return
	}

	refreshToken, err := h.jwtService.GenerateRefreshToken(user.ID, user.Username)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "server_error", "Failed to generate token")
		return
	}

	// Trả về response
	h.sendJSON(w, http.StatusCreated, AuthResponse{
		User:         user.ToPublic(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// Login xử lý đăng nhập
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Validate input
	if req.Username == "" || req.Password == "" {
		h.sendError(w, http.StatusBadRequest, "validation_error", "Username and password are required")
		return
	}

	// Tìm user
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := h.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		if err == repository.ErrUserNotFound {
			h.sendError(w, http.StatusUnauthorized, "invalid_credentials", "Invalid username or password")
			return
		}
		h.sendError(w, http.StatusInternalServerError, "server_error", "Failed to find user")
		return
	}

	// Kiểm tra password
	if !user.CheckPassword(req.Password) {
		h.sendError(w, http.StatusUnauthorized, "invalid_credentials", "Invalid username or password")
		return
	}

	// Cập nhật status sang online và last seen
	if err := h.userRepo.UpdateStatus(ctx, user.ID, "online"); err != nil {
		// Log error nhưng không fail request
		println("Error updating user status:", err.Error())
	}
	
	// Refresh user data sau khi update
	user, err = h.userRepo.FindByID(ctx, user.ID)
	if err != nil {
		// Nếu không refresh được, vẫn dùng user cũ
		println("Error refreshing user data:", err.Error())
	}

	// Generate tokens
	accessToken, err := h.jwtService.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "server_error", "Failed to generate token")
		return
	}

	refreshToken, err := h.jwtService.GenerateRefreshToken(user.ID, user.Username)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "server_error", "Failed to generate token")
		return
	}

	h.sendJSON(w, http.StatusOK, AuthResponse{
		User:         user.ToPublic(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// Logout xử lý đăng xuất
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	// Lấy user ID từ context (được set bởi middleware)
	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		h.sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	// Cập nhật status sang offline
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.userRepo.UpdateStatus(ctx, userID, "offline"); err != nil {
		// Log error nhưng vẫn trả về success
	}

	w.WriteHeader(http.StatusNoContent)
}

// RefreshToken xử lý refresh access token
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	var req struct {
		RefreshToken string `json:"refreshToken"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Validate và tạo access token mới
	newAccessToken, err := h.jwtService.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		h.sendError(w, http.StatusUnauthorized, "invalid_token", "Invalid or expired refresh token")
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]string{
		"accessToken": newAccessToken,
	})
}

// GetMe trả về thông tin user hiện tại
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET method is allowed")
		return
	}

	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		h.sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := h.userRepo.FindByID(ctx, userID)
	if err != nil {
		if err == repository.ErrUserNotFound {
			h.sendError(w, http.StatusNotFound, "user_not_found", "User not found")
			return
		}
		h.sendError(w, http.StatusInternalServerError, "server_error", "Failed to get user")
		return
	}

	h.sendJSON(w, http.StatusOK, user.ToPublic())
}

// validateRegisterRequest validate register request
func (h *AuthHandler) validateRegisterRequest(req *RegisterRequest) error {
	if req.Username == "" {
		return &ValidationError{Field: "username", Message: "Username is required"}
	}
	if len(req.Username) < 3 || len(req.Username) > 20 {
		return &ValidationError{Field: "username", Message: "Username must be between 3 and 20 characters"}
	}
	if req.Email == "" {
		return &ValidationError{Field: "email", Message: "Email is required"}
	}
	if !strings.Contains(req.Email, "@") {
		return &ValidationError{Field: "email", Message: "Invalid email format"}
	}
	if req.Password == "" {
		return &ValidationError{Field: "password", Message: "Password is required"}
	}
	if len(req.Password) < 6 {
		return &ValidationError{Field: "password", Message: "Password must be at least 6 characters"}
	}
	if req.DisplayName == "" {
		req.DisplayName = req.Username // Default to username
	}
	return nil
}

// ValidationError lỗi validation
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Helper methods
func (h *AuthHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *AuthHandler) sendError(w http.ResponseWriter, status int, errorCode, message string) {
	h.sendJSON(w, status, ErrorResponse{
		Error:   errorCode,
		Message: message,
	})
}
