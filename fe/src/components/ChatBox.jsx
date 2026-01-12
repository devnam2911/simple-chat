import React, { useEffect, useState } from 'react';
import MessageList from './MessageList';
import MessageInput from './MessageInput';
import RoomList from './Room/RoomList';
import TypingIndicator from './TypingIndicator';
import EncryptionSettings from './Encryption/EncryptionSettings';
import { useWebSocket } from '../hooks/useWebSocket';
import { useAuth } from '../contexts/AuthContext';
import { useRoom } from '../contexts/RoomContext';
import { useEncryption } from '../contexts/EncryptionContext';
import './ChatBox.css';

/**
 * Component chính của ứng dụng chat (với authentication & rooms)
 */
const ChatBox = () => {
  const { user, accessToken, logout } = useAuth();
  const { currentRoom } = useRoom();
  const { encryptionEnabled, encryptMessage, decryptMessage } = useEncryption();
  
  const [decryptedMessages, setDecryptedMessages] = useState([]);
  
  const wsUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8080/ws';
  const { 
    messages, 
    isConnected, 
    typingUsers,
    sendMessage, 
    sendTypingStart, 
    sendTypingStop 
  } = useWebSocket(wsUrl, accessToken);

  // Decrypt messages khi có thay đổi - với memoization để tránh re-decrypt
  useEffect(() => {
    console.log('=== Decrypt Effect ===');
    console.log('messages count:', messages.length);
    console.log('encryptionEnabled:', encryptionEnabled);
    
    const decryptAllMessages = async () => {
      const decrypted = await Promise.all(
        messages.map(async (msg) => {
          // Extract actual message from BroadcastMessage if needed
          const actualMsg = msg.message || msg;
          
          console.log('Processing message for decrypt:', actualMsg);
          
          // Check và decrypt nếu có prefix ENC:
          if (actualMsg.content && encryptionEnabled && actualMsg.content.startsWith('ENC:')) {
            try {
              const decryptedContent = await decryptMessage(actualMsg.content);
              return {
                ...msg,
                ...(msg.message && {
                  message: {
                    ...actualMsg,
                    content: decryptedContent,
                  }
                }),
                ...(!msg.message && {
                  content: decryptedContent,
                }),
              };
            } catch (error) {
              console.warn('Decrypt failed, keeping original:', error);
              return msg; // Keep original if decrypt fails
            }
          }
          return msg;
        })
      );
      console.log('Decrypted messages count:', decrypted.length);
      setDecryptedMessages(decrypted);
    };

    decryptAllMessages();
  }, [messages, encryptionEnabled]);

  // Filter messages theo room hiện tại
  const filteredMessages = currentRoom
    ? decryptedMessages.filter((msg) => {
        // Nếu message có structure từ BroadcastMessage
        if (msg.message && msg.roomId) {
          return msg.roomId === currentRoom.id;
        }
        // Nếu message trực tiếp có roomId
        return msg.roomId === currentRoom.id;
      })
    : decryptedMessages.filter((msg) => {
        // General chat: messages không có roomId
        if (msg.message && !msg.roomId) return true;
        return !msg.roomId;
      });
  
  console.log('=== Message Filtering ===');
  console.log('currentRoom:', currentRoom?.name || 'General');
  console.log('decryptedMessages count:', decryptedMessages.length);
  console.log('filteredMessages count:', filteredMessages.length);
  console.log('filteredMessages:', filteredMessages);

  const handleSendMessage = async (content, attachments = []) => {
    console.log('=== handleSendMessage (ChatBox) ===');
    console.log('content:', content);
    console.log('attachments:', attachments);
    
    const hasContent = content && content.trim() !== '';
    const hasAttachments = attachments && attachments.length > 0;
    
    // Validate: phải có content HOẶC attachments
    if (!hasContent && !hasAttachments) {
      console.error('handleSendMessage: No content and no attachments, not sending');
      return;
    }
    
    // Encrypt content nếu encryption enabled và có content
    let finalContent = content || '';
    if (encryptionEnabled && hasContent) {
      try {
        console.log('Encrypting message...');
        finalContent = await encryptMessage(content);
        console.log('Encrypted content:', finalContent);
      } catch (error) {
        console.error('Encryption error:', error);
        // Fallback to plaintext if encryption fails
        finalContent = content;
      }
    }
    
    console.log('Calling sendMessage with:', finalContent, 'attachments:', attachments.length);
    sendMessage(finalContent, currentRoom?.id, attachments);
  };

  const handleTypingStart = () => {
    sendTypingStart(currentRoom?.id);
  };

  const handleTypingStop = () => {
    sendTypingStop(currentRoom?.id);
  };

  // Get typing users cho room hiện tại
  const currentRoomKey = currentRoom?.id || 'general';
  const currentTypingUsers = (typingUsers[currentRoomKey] || []).filter(
    (username) => username !== user?.username
  );

  const handleLogout = () => {
    if (window.confirm('Bạn có chắc muốn đăng xuất?')) {
      logout();
    }
  };

  const getRoomTitle = () => {
    if (!currentRoom) return '🌐 General Chat';
    const icon = currentRoom.type === 'private' ? '🔒' : '🏠';
    return `${icon} ${currentRoom.name}`;
  };

  // Màn hình chat với room sidebar
  return (
    <div className="chat-app">
      <RoomList />
      
      <div className="chat-container">
        <div className="chat-header">
          <div className="header-content">
            <h2>{getRoomTitle()}</h2>
            {currentRoom?.description && (
              <div className="room-description-header">
                {currentRoom.description}
              </div>
            )}
            <div className="connection-status">
              <span className={`status-dot ${isConnected ? 'connected' : 'disconnected'}`}></span>
              <span>{isConnected ? 'Đã kết nối' : 'Đang kết nối...'}</span>
              {encryptionEnabled && <span className="encryption-badge">🔒 Đã mã hóa</span>}
            </div>
          </div>
          <div className="current-user">
            <EncryptionSettings />
            <span>Xin chào, <strong>{user?.displayName || user?.username}</strong></span>
            <button onClick={handleLogout} className="btn-logout">
              Đăng xuất
            </button>
          </div>
        </div>
        
        <MessageList 
          key={currentRoom?.id || 'general'} 
          messages={filteredMessages} 
          currentUsername={user?.username} 
        />
        
        <TypingIndicator typingUsers={currentTypingUsers} />
        
        <MessageInput 
          onSendMessage={handleSendMessage}
          onTypingStart={handleTypingStart}
          onTypingStop={handleTypingStop}
          disabled={!isConnected}
        />
      </div>
    </div>
  );
};

export default ChatBox;
