// API Service để gọi các endpoints
const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

/**
 * Token management - thống nhất dùng object
 */
const tokenHandlers = {
  getAccessToken: null,
  refreshAccessToken: null,
  clearAuth: null,
};

export function setTokenHandlers(handlers) {
  if (handlers.getAccessToken) tokenHandlers.getAccessToken = handlers.getAccessToken;
  if (handlers.refreshAccessToken) tokenHandlers.refreshAccessToken = handlers.refreshAccessToken;
  if (handlers.clearAuth) tokenHandlers.clearAuth = handlers.clearAuth;
}

/**
 * Helper để gọi API với auto-refresh token
 * Hỗ trợ cả JSON và FormData
 */
async function fetchAPI(endpoint, options = {}) {
  const url = `${API_BASE_URL}${endpoint}`;
  
  // Kiểm tra body có phải FormData không
  const isFormData = options.body instanceof FormData;
  
  const config = {
    ...options,
    headers: {
      // Không set Content-Type cho FormData (browser tự set với boundary)
      ...(isFormData ? {} : { 'Content-Type': 'application/json' }),
      ...options.headers,
    },
  };

  try {
    let response = await fetch(url, config);
    
    // Nếu bị 401 và có refresh token handler
    if (response.status === 401 && tokenHandlers.refreshAccessToken && !endpoint.includes('/auth/')) {
      try {
        // Thử refresh token
        const newAccessToken = await tokenHandlers.refreshAccessToken();
        
        // Retry request với token mới
        if (newAccessToken && config.headers.Authorization) {
          config.headers.Authorization = `Bearer ${newAccessToken}`;
          response = await fetch(url, config);
        }
      } catch (refreshError) {
        // Refresh failed → throw 401
        console.error('Token refresh failed:', refreshError);
        throw new APIError('unauthorized', 'Session expired. Please login again.', 401);
      }
    }
    
    // Parse JSON response
    const data = await response.json().catch(() => null);
    
    if (!response.ok) {
      throw new APIError(
        data?.error || 'api_error',
        data?.message || 'An error occurred',
        response.status
      );
    }
    
    return data;
  } catch (error) {
    if (error instanceof APIError) {
      throw error;
    }
    throw new APIError('network_error', 'Network error occurred', 0);
  }
}

/**
 * Custom API Error
 */
export class APIError extends Error {
  constructor(code, message, status) {
    super(message);
    this.code = code;
    this.status = status;
    this.name = 'APIError';
  }
}

/**
 * Auth API
 */
export const authAPI = {
  /**
   * Đăng ký user mới
   */
  register: async (username, email, password, displayName) => {
    return fetchAPI('/api/auth/register', {
      method: 'POST',
      body: JSON.stringify({
        username,
        email,
        password,
        displayName: displayName || username,
      }),
    });
  },

  /**
   * Đăng nhập
   */
  login: async (username, password) => {
    return fetchAPI('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({
        username,
        password,
      }),
    });
  },

  /**
   * Đăng xuất
   */
  logout: async (token) => {
    return fetchAPI('/api/auth/logout', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
  },

  /**
   * Lấy thông tin user hiện tại
   */
  getMe: async (token) => {
    return fetchAPI('/api/auth/me', {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
  },

  /**
   * Refresh access token
   */
  refreshToken: async (refreshToken) => {
    return fetchAPI('/api/auth/refresh', {
      method: 'POST',
      body: JSON.stringify({
        refreshToken,
      }),
    });
  },
};

/**
 * Message API
 */
export const messageAPI = {
  /**
   * Lấy lịch sử tin nhắn
   */
  getMessages: async () => {
    return fetchAPI('/api/messages', {
      method: 'GET',
    });
  },
};

/**
 * File API - dùng chung fetchAPI để có auto-refresh token
 */
export const fileAPI = {
  /**
   * Upload file
   */
  uploadFile: async (token, file) => {
    const formData = new FormData();
    formData.append('file', file);

    // Dùng fetchAPI chung - tự động có auto-refresh token
    return fetchAPI('/api/upload', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
      },
      body: formData,
    });
  },

  /**
   * Get file URL
   */
  getFileURL: (path) => {
    return `${API_BASE_URL}${path}`;
  },
};

/**
 * Room API
 */
export const roomAPI = {
  /**
   * Tạo room mới
   */
  createRoom: async (token, name, description, type = 'public') => {
    return fetchAPI('/api/rooms/create', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({
        name,
        description,
        type,
      }),
    });
  },

  /**
   * Lấy danh sách rooms user đã join
   */
  getRooms: async (token) => {
    return fetchAPI('/api/rooms', {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
  },

  /**
   * Lấy danh sách public rooms
   */
  getPublicRooms: async (token) => {
    return fetchAPI('/api/rooms/public', {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
  },

  /**
   * Lấy thông tin chi tiết room
   */
  getRoom: async (token, roomId) => {
    return fetchAPI(`/api/rooms/detail?id=${roomId}`, {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
  },

  /**
   * Join vào room
   */
  joinRoom: async (token, roomId) => {
    return fetchAPI('/api/rooms/join', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({
        roomId,
      }),
    });
  },

  /**
   * Rời khỏi room
   */
  leaveRoom: async (token, roomId) => {
    return fetchAPI('/api/rooms/leave', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({
        roomId,
      }),
    });
  },

  /**
   * Xóa room (chỉ owner)
   */
  deleteRoom: async (token, roomId) => {
    return fetchAPI(`/api/rooms/delete?id=${roomId}`, {
      method: 'DELETE',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
  },

  /**
   * Lấy tin nhắn của room
   */
  getRoomMessages: async (token, roomId) => {
    return fetchAPI(`/api/rooms/messages?roomId=${roomId}`, {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
  },
};
