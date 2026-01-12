# 💬 Chat Application - Full Featured

Ứng dụng chat realtime đầy đủ tính năng với Golang (Backend) và ReactJS (Frontend), bao gồm authentication, multiple rooms, typing indicators, file upload, và end-to-end encryption.

## 🎯 Tính năng

### ✅ Phase 1: Authentication & Authorization (HOÀN THÀNH)
- JWT-based authentication (access + refresh tokens)
- User registration & login với bcrypt password hashing
- Protected WebSocket connections
- Token management trong localStorage
- User sessions & status (online/offline)
- Secure password validation

### ✅ Phase 2: Multiple Rooms/Channels (HOÀN THÀNH)
- Create/join/leave rooms
- Public & private rooms
- Room sidebar với real-time member count
- Room-specific messaging
- Browse public rooms modal
- Room management (owner can delete)
- Room descriptions & metadata

### ✅ Phase 3: Typing Indicators & Read Receipts (HOÀN THÀNH)
- Real-time typing events qua WebSocket
- Auto-timeout sau 3 giây không typing
- Hiển thị "X đang nhập..." với animated dots
- Room-specific typing indicators
- Typing state management per room

### ✅ Phase 4: Upload Files/Images (HOÀN THÀNH)
- File upload với validation (max 10MB)
- Image upload & preview
- Supported formats: JPG, PNG, GIF, WebP, PDF, DOC, TXT, ZIP
- File attachments trong messages
- Image thumbnails trong chat
- Click to download/view files
- Local file storage on backend

### ✅ Phase 5: End-to-End Encryption (HOÀN THÀNH)
- Client-side encryption với Web Crypto API
- AES-GCM 256-bit encryption
- Key generation & secure storage
- Export/Import keys cho multiple devices
- Optional encryption (user can toggle on/off)
- Visual indicator khi encryption enabled
- Backward compatible (plaintext + encrypted messages)

## 🛠️ Tech Stack

**Backend:**
- Golang 1.21
- Gorilla WebSocket
- MongoDB Driver
- JWT (golang-jwt/jwt)
- bcrypt
- File I/O for uploads

**Frontend:**
- React 18
- Vite
- Context API (State Management)
- WebSocket API
- Web Crypto API (for E2E encryption)
- FormData API (for file upload)

**Infrastructure:**
- Docker & Docker Compose
- MongoDB 7.0
- Nginx (production)

## 📦 Cấu trúc project

```
chat/
├── be/                                 # Backend (Golang)
│   ├── cmd/server/main.go             # Entry point
│   ├── internal/
│   │   ├── handler/
│   │   │   ├── auth.go                # Auth handlers
│   │   │   ├── room.go                # Room handlers
│   │   │   ├── file.go                # File upload handler
│   │   │   ├── websocket.go           # WebSocket (legacy)
│   │   │   ├── websocket_auth.go      # WebSocket với auth
│   │   │   ├── websocket_rooms.go     # Room-based messaging
│   │   │   ├── websocket_typing.go    # Typing indicators
│   │   │   └── typing.go              # Typing manager
│   │   ├── middleware/
│   │   │   └── auth.go                # Auth middleware
│   │   ├── model/
│   │   │   ├── user.go                # User model
│   │   │   ├── message.go             # Message model (with attachments)
│   │   │   └── room.go                # Room model
│   │   ├── repository/
│   │   │   ├── user_repository.go
│   │   │   ├── message_repository.go
│   │   │   └── room_repository.go
│   │   └── service/
│   │       └── jwt_service.go         # JWT service
│   ├── uploads/                       # Uploaded files storage
│   ├── go.mod
│   └── Dockerfile
├── fe/                                 # Frontend (ReactJS)
│   ├── src/
│   │   ├── components/
│   │   │   ├── Auth/
│   │   │   │   ├── AuthForm.jsx       # Login/Register form
│   │   │   │   └── AuthForm.css
│   │   │   ├── Room/
│   │   │   │   ├── RoomList.jsx       # Room sidebar
│   │   │   │   └── CreateRoomModal.jsx
│   │   │   ├── FileUpload/
│   │   │   │   ├── FilePicker.jsx     # File picker button
│   │   │   │   └── FilePreview.jsx    # Display attachments
│   │   │   ├── Encryption/
│   │   │   │   └── EncryptionSettings.jsx  # E2E settings
│   │   │   ├── ChatBox.jsx            # Main chat component
│   │   │   ├── MessageList.jsx        # Message list
│   │   │   ├── MessageInput.jsx       # Input box
│   │   │   └── TypingIndicator.jsx    # Typing indicator
│   │   ├── contexts/
│   │   │   ├── AuthContext.jsx        # Auth state management
│   │   │   ├── RoomContext.jsx        # Room state
│   │   │   └── EncryptionContext.jsx  # Encryption state
│   │   ├── hooks/
│   │   │   └── useWebSocket.js        # WebSocket hook
│   │   ├── services/
│   │   │   ├── api.js                 # API service
│   │   │   └── crypto.js              # Encryption service
│   │   └── App.jsx
│   ├── package.json
│   └── Dockerfile
├── uploads/                            # Backend uploads directory
├── docker-compose.yml                  # Docker orchestration
├── Makefile                            # Commands
└── README.md
```

## 🚀 Cài đặt và chạy

### Yêu cầu

- Docker & Docker Compose
- Make (optional, nhưng recommended)

### Khởi động nhanh

```bash
# Clone project (hoặc cd vào thư mục project)
cd chat

# Khởi động toàn bộ ứng dụng
make run

# Hoặc không dùng make:
docker-compose up -d
```

Ứng dụng sẽ chạy tại:
- **Frontend**: http://localhost:3000
- **Backend**: http://localhost:8080
- **MongoDB**: mongodb://localhost:27017

### Tắt ứng dụng

```bash
make down

# Hoặc:
docker-compose down
```

## 📝 Các lệnh Makefile

```bash
make help              # Hiển thị tất cả lệnh có sẵn
make run               # Khởi động ứng dụng
make down              # Tắt ứng dụng
make build             # Build lại images
make restart           # Khởi động lại
make clean             # Xóa toàn bộ (containers + volumes + images)
make logs              # Xem logs tất cả services
make logs-backend      # Xem logs Backend
make logs-frontend     # Xem logs Frontend
make logs-mongodb      # Xem logs MongoDB
make status            # Kiểm tra trạng thái services
make test-connection   # Test kết nối đến services
```

## 🧪 Development

### Chạy Backend riêng (không dùng Docker)

```bash
cd be
go mod download
mkdir uploads  # Tạo thư mục uploads
export MONGO_URI=mongodb://localhost:27017
export PORT=8080
export JWT_SECRET=your-secret-key
go run cmd/server/main.go
```

### Chạy Frontend riêng (không dùng Docker)

```bash
cd fe
npm install

# Tạo file .env
cat > .env << EOF
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080/ws
EOF

npm run dev
```

## 🏗️ API Endpoints

### Auth Endpoints:
- `POST /api/auth/register` - Đăng ký user mới
- `POST /api/auth/login` - Đăng nhập
- `POST /api/auth/logout` - Đăng xuất (protected)
- `POST /api/auth/refresh` - Refresh access token
- `GET /api/auth/me` - Lấy thông tin user (protected)

### Room Endpoints:
- `POST /api/rooms/create` - Tạo room mới (protected)
- `GET /api/rooms` - Lấy rooms của user (protected)
- `GET /api/rooms/public` - Lấy public rooms (protected)
- `POST /api/rooms/join` - Join room (protected)
- `POST /api/rooms/leave` - Leave room (protected)
- `DELETE /api/rooms/delete` - Xóa room (protected, owner only)
- `GET /api/rooms/messages?roomId=xxx` - Lấy messages của room (protected)

### File Endpoints:
- `POST /api/upload` - Upload file (protected, max 10MB)
- `GET /uploads/:filename` - Serve uploaded files

### WebSocket:
- `ws://localhost:8080/ws?token=<access_token>`

**Message Types:**
```json
// Regular message
{
  "type": "message",
  "content": "Hello",
  "roomId": "optional",
  "attachments": []  // optional
}

// Typing indicators
{
  "type": "typing_start",
  "roomId": "optional"
}

{
  "type": "typing_stop",
  "roomId": "optional"
}
```

## 📱 Sử dụng

### 1. Đăng ký / Đăng nhập
- Mở http://localhost:3000
- Đăng ký tài khoản mới hoặc đăng nhập
- System sẽ tự động generate JWT tokens

### 2. Chat trong General Room
- Sau khi đăng nhập, bạn sẽ vào General Chat
- Nhập tin nhắn và gửi
- Mở nhiều tab để test realtime chat

### 3. Tạo & Join Rooms
- Click ➕ để tạo room mới
- Chọn public hoặc private
- Click 🔍 để browse public rooms
- Join vào room bất kỳ
- Chat trong room đó

### 4. Upload Files/Images
- Click 📎 để chọn file
- Supported: Images (JPG, PNG, GIF, WebP) & Files (PDF, DOC, TXT, ZIP)
- Max size: 10MB
- File sẽ hiển thị ngay trong chat

### 5. Enable Encryption
- Click 🔓 để mở Encryption Settings
- Chọn "Tạo Key Mới" để generate key
- Copy key để backup
- Tin nhắn sẽ được mã hóa end-to-end
- Import key trên thiết bị khác để đọc tin cũ

## 🔐 Security Features

### Authentication:
- ✅ JWT with short-lived access tokens (15 min)
- ✅ Long-lived refresh tokens (7 days)
- ✅ bcrypt password hashing (cost 10)
- ✅ Protected WebSocket connections
- ✅ Token validation middleware

### Encryption:
- ✅ AES-GCM 256-bit encryption
- ✅ Random IV per message
- ✅ Client-side encryption (E2E)
- ✅ Key stored in localStorage (can be improved with IndexedDB)
- ✅ Optional (user can disable)

### File Upload:
- ✅ File type validation
- ✅ File size limits (10MB)
- ✅ Directory traversal protection
- ✅ Unique filename generation
- ✅ Authenticated uploads only

## 🔧 Cấu hình

### Backend Environment Variables

```bash
MONGO_URI=mongodb://localhost:27017    # MongoDB connection string
PORT=8080                               # Server port
JWT_SECRET=your-secret-key              # JWT secret key (CHANGE IN PRODUCTION!)
```

### Frontend Environment Variables

```bash
VITE_API_URL=http://localhost:8080     # Backend API URL
VITE_WS_URL=ws://localhost:8080/ws     # WebSocket URL
```

## 🐛 Troubleshooting

### Lỗi "Invalid token" khi connect WebSocket

Token có thể đã hết hạn. Refresh page để lấy token mới hoặc đăng nhập lại.

### Lỗi upload file "File too large"

File vượt quá 10MB. Nén hoặc chọn file nhỏ hơn.

### Không thể giải mã tin nhắn

- Đảm bảo đã enable encryption
- Đảm bảo đang dùng đúng key
- Import key từ thiết bị đã gửi tin nhắn
- Nếu người gửi không enable encryption, tin nhắn sẽ là plaintext

### Port đã được sử dụng

Thay đổi port trong `docker-compose.yml`:

```yaml
services:
  backend:
    ports:
      - "8081:8080"  # Đổi 8080 thành 8081
  
  frontend:
    ports:
      - "3001:80"    # Đổi 3000 thành 3001
```

## 📊 Performance & Scalability

**Current Implementation:**
- Single server instance
- Local file storage
- In-memory typing state
- MongoDB for persistence

**Production Recommendations:**
- Add Redis for typing state & session management
- Use S3/MinIO for file storage
- Implement rate limiting
- Add horizontal scaling with load balancer
- Use MongoDB replica set
- Add CDN for static files
- Implement message pagination
- Add database indexes

## 🎯 Future Enhancements

Potential improvements:
- Voice/Video calls (WebRTC)
- Message reactions & threads
- User mentions & notifications
- Search messages
- Message editing & deletion
- User profiles & avatars
- Admin panel
- Message history export
- Mobile app (React Native)
- Desktop app (Electron)

## 📄 License

MIT

## 👨‍💻 Author

Built with ❤️ using Golang, React, and modern web technologies.

---

## 🎉 Tổng kết

Ứng dụng chat đầy đủ tính năng với **5 phases hoàn chỉnh**:

1. ✅ **Authentication** - Secure JWT-based auth
2. ✅ **Multiple Rooms** - Public/Private rooms
3. ✅ **Typing Indicators** - Real-time typing status
4. ✅ **File Upload** - Images & documents
5. ✅ **E2E Encryption** - Client-side encryption

**Ready for production với một số điều chỉnh về security và scalability!** 🚀
