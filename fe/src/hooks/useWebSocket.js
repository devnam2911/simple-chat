import { useEffect, useRef, useState } from 'react';

/**
 * Custom hook để quản lý WebSocket connection với authentication
 */
export const useWebSocket = (url, token) => {
  const [messages, setMessages] = useState([]);
  const [isConnected, setIsConnected] = useState(false);
  const [typingUsers, setTypingUsers] = useState({});  // { roomId: [usernames] }
  const wsRef = useRef(null);
  const reconnectTimeoutRef = useRef(null);
  const typingTimeoutRef = useRef({});

  useEffect(() => {
    if (!token) {
      // Không connect nếu chưa có token
      return;
    }

    connect();

    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, [url, token]);

  const connect = () => {
    if (!token) {
      console.error('Cannot connect without token');
      return;
    }

    try {
      // Thêm token vào URL query param
      const wsUrl = `${url}?token=${token}`;
      const ws = new WebSocket(wsUrl);

      ws.onopen = () => {
        console.log('WebSocket connected');
        setIsConnected(true);
      };

      ws.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          
          console.log('WebSocket received:', data.type || 'unknown', data);
          
          // Handle different message types
          if (data.type === 'typing_start' || data.type === 'typing_stop') {
            // Handle typing events - KHÔNG add vào messages
            console.log('Typing event detected, not adding to messages');
            handleTypingEvent(data);
          } else if (data.type === 'message') {
            // Regular message
            console.log('Message event detected, adding to messages');
            console.log('Current messages count:', messages.length);
            setMessages((prev) => {
              const newMessages = [...prev, data];
              console.log('New messages count:', newMessages.length);
              return newMessages;
            });
          } else {
            // Unknown type, log và ignore
            console.warn('Unknown message type received:', data);
          }
        } catch (error) {
          console.error('Error parsing message:', error);
        }
      };

      ws.onerror = (error) => {
        console.error('WebSocket error:', error);
      };

      ws.onclose = () => {
        console.log('WebSocket disconnected');
        setIsConnected(false);
        
        // Tự động reconnect sau 3 giây (nếu vẫn có token)
        if (token) {
          reconnectTimeoutRef.current = setTimeout(() => {
            console.log('Attempting to reconnect...');
            connect();
          }, 3000);
        }
      };

      wsRef.current = ws;
    } catch (error) {
      console.error('Error connecting to WebSocket:', error);
    }
  };

  const handleTypingEvent = (data) => {
    // data.type = "typing_start" hoặc "typing_stop"
    // data.message = { type, userID, username, roomID }
    const { message, roomId } = data;
    const room = roomId || 'general';
    const username = message?.username;
    
    if (!username) {
      console.warn('Typing event missing username:', data);
      return;
    }
    
    console.log('Processing typing event:', data.type, 'for user:', username, 'in room:', room);
    
    if (data.type === 'typing_start') {
      setTypingUsers((prev) => {
        const roomTyping = prev[room] || [];
        if (!roomTyping.includes(username)) {
          return {
            ...prev,
            [room]: [...roomTyping, username],
          };
        }
        return prev;
      });

      // KHÔNG dùng timeout - chờ typing_stop từ server khi user bấm Send
      // Safety timeout 5 phút - chỉ dùng khi typing_stop bị mất (disconnect, v.v.)
      const timeoutKey = room + '_' + username;
      if (typingTimeoutRef.current[timeoutKey]) {
        clearTimeout(typingTimeoutRef.current[timeoutKey]);
      }
      
      typingTimeoutRef.current[timeoutKey] = setTimeout(() => {
        setTypingUsers((prev) => {
          const roomTyping = (prev[room] || []).filter((u) => u !== username);
          return {
            ...prev,
            [room]: roomTyping,
          };
        });
      }, 300000); // 5 phút - safety net
      
    } else if (data.type === 'typing_stop') {
      setTypingUsers((prev) => {
        const roomTyping = (prev[room] || []).filter((u) => u !== username);
        return {
          ...prev,
          [room]: roomTyping,
        };
      });
      
      // Clear timeout
      const timeoutKey = room + '_' + username;
      if (typingTimeoutRef.current[timeoutKey]) {
        clearTimeout(typingTimeoutRef.current[timeoutKey]);
        delete typingTimeoutRef.current[timeoutKey];
      }
    }
  };

  const sendMessage = (content, roomId = null, attachments = []) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      const message = {
        type: 'message',
        content,
        ...(roomId && { roomId }), // Thêm roomId nếu có
        ...(attachments.length > 0 && { attachments }), // Thêm attachments nếu có
      };
      wsRef.current.send(JSON.stringify(message));
    } else {
      console.error('WebSocket is not connected');
    }
  };

  const sendTypingStart = (roomId = null) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      const message = {
        type: 'typing_start',
        ...(roomId && { roomId }),
      };
      wsRef.current.send(JSON.stringify(message));
    }
  };

  const sendTypingStop = (roomId = null) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      const message = {
        type: 'typing_stop',
        ...(roomId && { roomId }),
      };
      wsRef.current.send(JSON.stringify(message));
    }
  };

  return {
    messages,
    isConnected,
    typingUsers,
    sendMessage,
    sendTypingStart,
    sendTypingStop,
  };
};
