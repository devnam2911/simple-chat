import React, { createContext, useContext, useState, useEffect } from 'react';
import { roomAPI } from '../services/api';
import { useAuth } from './AuthContext';

const RoomContext = createContext(null);

/**
 * RoomProvider component
 */
export const RoomProvider = ({ children }) => {
  const { accessToken } = useAuth();
  const [rooms, setRooms] = useState([]);
  const [publicRooms, setPublicRooms] = useState([]);
  const [currentRoom, setCurrentRoom] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  /**
   * Load user's rooms
   */
  const loadRooms = async () => {
    if (!accessToken) return;

    setLoading(true);
    setError(null);

    try {
      const data = await roomAPI.getRooms(accessToken);
      setRooms(data || []);
    } catch (err) {
      setError(err.message);
      console.error('Error loading rooms:', err);
    } finally {
      setLoading(false);
    }
  };

  /**
   * Load public rooms
   */
  const loadPublicRooms = async () => {
    if (!accessToken) return;

    setLoading(true);
    setError(null);

    try {
      const data = await roomAPI.getPublicRooms(accessToken);
      setPublicRooms(data || []);
    } catch (err) {
      setError(err.message);
      console.error('Error loading public rooms:', err);
    } finally {
      setLoading(false);
    }
  };

  /**
   * Tạo room mới
   */
  const createRoom = async (name, description, type = 'public') => {
    if (!accessToken) return;

    setLoading(true);
    setError(null);

    try {
      const newRoom = await roomAPI.createRoom(accessToken, name, description, type);
      setRooms((prev) => [newRoom, ...prev]);
      return newRoom;
    } catch (err) {
      setError(err.message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  /**
   * Join room
   */
  const joinRoom = async (roomId) => {
    if (!accessToken) return;

    setLoading(true);
    setError(null);

    try {
      await roomAPI.joinRoom(accessToken, roomId);
      // Reload rooms to include new room
      await loadRooms();
    } catch (err) {
      setError(err.message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  /**
   * Leave room
   */
  const leaveRoom = async (roomId) => {
    if (!accessToken) return;

    setLoading(true);
    setError(null);

    try {
      await roomAPI.leaveRoom(accessToken, roomId);
      setRooms((prev) => prev.filter((r) => r.id !== roomId));
      
      // Nếu đang ở room này, chuyển về general chat
      if (currentRoom?.id === roomId) {
        setCurrentRoom(null);
      }
    } catch (err) {
      setError(err.message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  /**
   * Delete room (owner only)
   */
  const deleteRoom = async (roomId) => {
    if (!accessToken) return;

    setLoading(true);
    setError(null);

    try {
      await roomAPI.deleteRoom(accessToken, roomId);
      setRooms((prev) => prev.filter((r) => r.id !== roomId));
      
      // Nếu đang ở room này, chuyển về general chat
      if (currentRoom?.id === roomId) {
        setCurrentRoom(null);
      }
    } catch (err) {
      setError(err.message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  /**
   * Select room để chat
   */
  const selectRoom = (room) => {
    setCurrentRoom(room);
  };

  /**
   * Clear room selection (về general chat)
   */
  const clearRoom = () => {
    setCurrentRoom(null);
  };

  // Load rooms khi có token
  useEffect(() => {
    if (accessToken) {
      loadRooms();
    }
  }, [accessToken]);

  const value = {
    rooms,
    publicRooms,
    currentRoom,
    loading,
    error,
    loadRooms,
    loadPublicRooms,
    createRoom,
    joinRoom,
    leaveRoom,
    deleteRoom,
    selectRoom,
    clearRoom,
  };

  return <RoomContext.Provider value={value}>{children}</RoomContext.Provider>;
};

/**
 * Hook để sử dụng RoomContext
 */
export const useRoom = () => {
  const context = useContext(RoomContext);
  if (!context) {
    throw new Error('useRoom must be used within RoomProvider');
  }
  return context;
};
