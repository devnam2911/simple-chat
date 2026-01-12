# Token Refresh Fix

## Vấn đề:
- API calls bị 401 Unauthorized khi access token expired
- Không có cơ chế tự động refresh token
- User phải logout và login lại mỗi khi token expired

## Giải pháp:

### 1. Auto-Refresh Token Interceptor

Thêm logic tự động refresh token trong `fetchAPI` helper:

```javascript
// Khi nhận 401 response:
1. Kiểm tra có refresh token handler không
2. Gọi refreshAccessToken() để lấy token mới
3. Retry request với token mới
4. Nếu refresh failed → logout user
```

### 2. Token Handlers Setup

Trong `AuthContext.jsx`:
- Export `setTokenHandlers()` từ api.js
- Setup handlers khi component mount
- Handlers bao gồm:
  - `getAccessToken()`: Lấy token hiện tại
  - `refreshAccessToken()`: Refresh và update token mới

### 3. Flow:

```
API Call → 401 Response
    ↓
Check if refresh available
    ↓
Call refreshAccessToken()
    ↓
Get new access token
    ↓
Retry original request
    ↓
Success ✅

If refresh fails:
    ↓
Clear auth & logout
    ↓
Redirect to login
```

### 4. Improvements:

**Nút Logout:**
- Tăng size và visibility
- Better hover effects
- Clear visual feedback

**Error Handling:**
- Proper error messages
- User-friendly notifications
- Auto-logout on refresh failure

## Testing:

1. Login → Đợi access token expired (15 phút)
2. Thực hiện API call (vd: getRooms)
3. ✅ Tự động refresh token
4. ✅ Request thành công
5. ✅ Không cần login lại

## Files Modified:
- `fe/src/services/api.js` - Auto-refresh interceptor
- `fe/src/contexts/AuthContext.jsx` - Token handlers setup
- `fe/src/components/ChatBox.css` - Improved logout button styling
