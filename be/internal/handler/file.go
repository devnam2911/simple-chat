package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	MaxFileSize   = 10 << 20 // 10 MB
	UploadDir     = "./uploads"
	AllowedImages = ".jpg,.jpeg,.png,.gif,.webp"
	AllowedFiles  = ".pdf,.doc,.docx,.txt,.zip,.rar"
)

// FileHandler xử lý upload files
type FileHandler struct {
	uploadDir string
}

// NewFileHandler tạo file handler mới
func NewFileHandler(uploadDir string) *FileHandler {
	// Tạo upload directory nếu chưa tồn tại
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Printf("Error creating upload directory: %v", err)
	}

	return &FileHandler{
		uploadDir: uploadDir,
	}
}

// FileUploadResponse response sau khi upload
type FileUploadResponse struct {
	FileID   string `json:"fileId"`
	Filename string `json:"filename"`
	FileType string `json:"fileType"` // "image" or "file"
	FileSize int64  `json:"fileSize"`
	URL      string `json:"url"`
}

// UploadFile xử lý upload file
func (h *FileHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	// Lấy user ID từ context (authenticated)
	userID, ok := r.Context().Value("userID").(primitive.ObjectID)
	if !ok {
		sendError(w, http.StatusUnauthorized, "unauthorized", "User not authenticated")
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(MaxFileSize); err != nil {
		sendError(w, http.StatusBadRequest, "file_too_large", "File size exceeds 10MB")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid_file", "Invalid file upload")
		return
	}
	defer file.Close()

	// Validate file type
	filename := header.Filename
	ext := strings.ToLower(filepath.Ext(filename))
	fileType := h.getFileType(ext)

	if fileType == "" {
		sendError(w, http.StatusBadRequest, "invalid_file_type", "File type not allowed")
		return
	}

	// Validate file size
	if header.Size > MaxFileSize {
		sendError(w, http.StatusBadRequest, "file_too_large", "File size exceeds 10MB")
		return
	}

	// Generate unique filename
	fileID := h.generateFileID(userID, filename)
	savedFilename := fileID + ext

	// Save file
	destPath := filepath.Join(h.uploadDir, savedFilename)
	destFile, err := os.Create(destPath)
	if err != nil {
		log.Printf("Error creating file: %v", err)
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to save file")
		return
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, file); err != nil {
		log.Printf("Error saving file: %v", err)
		sendError(w, http.StatusInternalServerError, "server_error", "Failed to save file")
		return
	}

	// Return response
	response := FileUploadResponse{
		FileID:   fileID,
		Filename: filename,
		FileType: fileType,
		FileSize: header.Size,
		URL:      fmt.Sprintf("/uploads/%s", savedFilename),
	}

	sendJSON(w, http.StatusOK, response)
}

// getFileType xác định loại file
func (h *FileHandler) getFileType(ext string) string {
	if strings.Contains(AllowedImages, ext) {
		return "image"
	}
	if strings.Contains(AllowedFiles, ext) {
		return "file"
	}
	return ""
}

// generateFileID tạo unique file ID
func (h *FileHandler) generateFileID(userID primitive.ObjectID, filename string) string {
	data := fmt.Sprintf("%s-%s-%d", userID.Hex(), filename, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:16] // Lấy 16 ký tự đầu
}

// ServeFile serve uploaded files
func (h *FileHandler) ServeFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get filename from URL
	filename := filepath.Base(r.URL.Path)
	if filename == "." || filename == "/" {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Security: prevent directory traversal
	filename = filepath.Clean(filename)
	if strings.Contains(filename, "..") {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	filePath := filepath.Join(h.uploadDir, filename)

	// Check file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Set appropriate content type
	ext := strings.ToLower(filepath.Ext(filename))
	contentType := h.getContentType(ext)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000") // Cache 1 year

	// Serve file
	http.ServeFile(w, r, filePath)
}

// getContentType trả về content type dựa vào extension
func (h *FileHandler) getContentType(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	case ".zip":
		return "application/zip"
	case ".rar":
		return "application/x-rar-compressed"
	default:
		return "application/octet-stream"
	}
}
