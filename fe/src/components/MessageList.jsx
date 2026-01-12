import React, { useEffect, useRef } from 'react';
import FilePreview from './FileUpload/FilePreview';
import './MessageList.css';

/**
 * Component hiển thị danh sách tin nhắn
 */
const MessageList = ({ messages, currentUsername }) => {
  const messagesEndRef = useRef(null);
  const isInitialLoadRef = useRef(true);
  const prevMessagesLengthRef = useRef(0);

  // Scroll xuống cuối - có thể force hoặc smart
  const scrollToBottom = (force = false) => {
    if (messagesEndRef.current) {
      if (force) {
        // Force scroll ngay lập tức (không animation)
        messagesEndRef.current.scrollIntoView({ behavior: 'auto' });
      } else {
        // Smart scroll - chỉ khi gần bottom
        const container = messagesEndRef.current.parentElement;
        if (container) {
          const isNearBottom = container.scrollHeight - container.scrollTop - container.clientHeight < 100;
          if (isNearBottom) {
            messagesEndRef.current.scrollIntoView({ behavior: 'smooth' });
          }
        }
      }
    }
  };

  // Initial load - scroll xuống cuối ngay lập tức
  useEffect(() => {
    if (isInitialLoadRef.current && messages.length > 0) {
      // Delay nhỏ để đảm bảo DOM đã render
      setTimeout(() => {
        scrollToBottom(true);
        isInitialLoadRef.current = false;
      }, 100);
    }
  }, [messages.length]);

  // Khi có tin nhắn mới - force scroll nếu là tin nhắn của mình, smart scroll nếu của người khác
  useEffect(() => {
    if (!isInitialLoadRef.current && messages.length > prevMessagesLengthRef.current) {
      // Check tin nhắn mới nhất có phải của mình không
      const lastMsg = messages[messages.length - 1];
      const actualLastMsg = lastMsg?.message || lastMsg;
      const isOwnMessage = actualLastMsg?.username === currentUsername;
      
      if (isOwnMessage) {
        // Tin nhắn của mình → force scroll ngay lập tức
        setTimeout(() => scrollToBottom(true), 50);
      } else {
        // Tin nhắn của người khác → smart scroll (chỉ khi đang ở gần bottom)
        scrollToBottom(false);
      }
    }
    prevMessagesLengthRef.current = messages.length;
  }, [messages, currentUsername]);

  const formatTime = (timestamp) => {
    const date = new Date(timestamp);
    return date.toLocaleTimeString('vi-VN', {
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  return (
    <div className="message-list">
      {messages.length === 0 ? (
        <div className="empty-state">
          <p>Chưa có tin nhắn nào. Hãy bắt đầu cuộc trò chuyện! 💬</p>
        </div>
      ) : (
        messages.map((msg, index) => {
          // Extract actual message from BroadcastMessage wrapper
          const actualMsg = msg.message || msg;
          const isOwnMessage = actualMsg.username === currentUsername;
          
          console.log('Rendering message:', actualMsg);
          
          return (
            <div
              key={actualMsg.id || index}
              className={`message ${isOwnMessage ? 'own-message' : 'other-message'}`}
            >
              {!isOwnMessage && (
                <div className="message-username">{actualMsg.username}</div>
              )}
              <div className="message-content">
                {actualMsg.content && <p>{actualMsg.content}</p>}
                {actualMsg.attachments && actualMsg.attachments.length > 0 && (
                  <FilePreview attachments={actualMsg.attachments} />
                )}
                <span className="message-time">{formatTime(actualMsg.timestamp)}</span>
              </div>
            </div>
          );
        })
      )}
      <div ref={messagesEndRef} />
    </div>
  );
};

export default MessageList;
