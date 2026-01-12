import React, { createContext, useContext, useState, useEffect } from 'react';
import { authAPI, APIError, setTokenHandlers } from '../services/api';

const AuthContext = createContext(null);

/**
 * Token storage keys
 */
const ACCESS_TOKEN_KEY = 'chat_access_token';
const REFRESH_TOKEN_KEY = 'chat_refresh_token';
const USER_KEY = 'chat_user';

/**
 * AuthProvider component
 */
export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  const [accessToken, setAccessToken] = useState(null);
  const [refreshToken, setRefreshToken] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // Load tokens từ localStorage khi mount
  useEffect(() => {
    const savedAccessToken = localStorage.getItem(ACCESS_TOKEN_KEY);
    const savedRefreshToken = localStorage.getItem(REFRESH_TOKEN_KEY);
    const savedUser = localStorage.getItem(USER_KEY);

    if (savedAccessToken && savedUser) {
      setAccessToken(savedAccessToken);
      setRefreshToken(savedRefreshToken);
      setUser(JSON.parse(savedUser));
    }

    setLoading(false);
  }, []);

  // Setup token handlers cho API service
  useEffect(() => {
    setTokenHandlers({
      // Getter để lấy access token hiện tại
      getAccessToken: () => accessToken,
      // Function để refresh token
      refreshAccessToken: async () => {
        if (!refreshToken) {
          throw new Error('No refresh token available');
        }

        try {
          const data = await authAPI.refreshToken(refreshToken);
          setAccessToken(data.accessToken);
          localStorage.setItem(ACCESS_TOKEN_KEY, data.accessToken);
          return data.accessToken;
        } catch (err) {
          // Nếu refresh token expired, logout
          clearAuth();
          throw err;
        }
      },
      // Function để clear auth (logout)
      clearAuth: clearAuth,
    });
  }, [accessToken, refreshToken]);

  /**
   * Save tokens và user info
   */
  const saveAuth = (authData) => {
    const { user, accessToken, refreshToken } = authData;
    
    setUser(user);
    setAccessToken(accessToken);
    setRefreshToken(refreshToken);

    localStorage.setItem(ACCESS_TOKEN_KEY, accessToken);
    localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
    localStorage.setItem(USER_KEY, JSON.stringify(user));
  };

  /**
   * Clear tokens và user info
   */
  const clearAuth = () => {
    setUser(null);
    setAccessToken(null);
    setRefreshToken(null);

    localStorage.removeItem(ACCESS_TOKEN_KEY);
    localStorage.removeItem(REFRESH_TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
  };

  /**
   * Đăng ký
   */
  const register = async (username, email, password, displayName) => {
    setLoading(true);
    setError(null);

    try {
      const data = await authAPI.register(username, email, password, displayName);
      saveAuth(data);
      return data;
    } catch (err) {
      setError(err.message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  /**
   * Đăng nhập
   */
  const login = async (username, password) => {
    setLoading(true);
    setError(null);

    try {
      const data = await authAPI.login(username, password);
      saveAuth(data);
      return data;
    } catch (err) {
      setError(err.message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  /**
   * Đăng xuất
   */
  const logout = async () => {
    setLoading(true);
    setError(null);

    try {
      if (accessToken) {
        await authAPI.logout(accessToken);
      }
    } catch (err) {
      console.error('Logout error:', err);
    } finally {
      clearAuth();
      setLoading(false);
    }
  };

  /**
   * Refresh access token
   */
  const refresh = async () => {
    if (!refreshToken) {
      throw new Error('No refresh token available');
    }

    try {
      const data = await authAPI.refreshToken(refreshToken);
      setAccessToken(data.accessToken);
      localStorage.setItem(ACCESS_TOKEN_KEY, data.accessToken);
      return data.accessToken;
    } catch (err) {
      // Nếu refresh token expired, logout
      clearAuth();
      throw err;
    }
  };

  const value = {
    user,
    accessToken,
    refreshToken,
    loading,
    error,
    isAuthenticated: !!user && !!accessToken,
    register,
    login,
    logout,
    refresh,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

/**
 * Hook để sử dụng AuthContext
 */
export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return context;
};
