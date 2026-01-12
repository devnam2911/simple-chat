import React, { useState, useRef, useEffect } from 'react';
import FilePicker from './FileUpload/FilePicker';
import { fileAPI } from '../services/api';
import './MessageInput.css';

/**
 * Component để nhập và gửi tin nhắn
 */
const MessageInput = ({ onSendMessage, onTypingStart, onTypingStop, disabled }) => {
  const [message, setMessage] = useState('');
  const [attachments, setAttachments] = useState([]);
  const [isSending, setIsSending] = useState(false);
  const isTypingRef = useRef(false);
  const lastSentMessageRef = useRef('');
  const isComposingRef = useRef(false); // Để track IME composition (Vietnamese input)

  useEffect(() => {
    // Cleanup khi unmount - gửi typing_stop nếu đang typing
    return () => {
      if (isTypingRef.current && onTypingStop) {
        onTypingStop();
      }
    };
  }, [onTypingStop]);

  const handleChange = (e) => {
    const newMessage = e.target.value;
    setMessage(newMessage);

    // Typing indicator logic - KHÔNG dùng timeout
    // Gửi typing_start khi bắt đầu gõ
    // Chỉ gửi typing_stop khi bấm Send (trong handleSubmit)
    if (onTypingStart && onTypingStop) {
      if (newMessage.trim()) {
        // Có text - bắt đầu typing (nếu chưa)
        if (!isTypingRef.current) {
          onTypingStart();
          isTypingRef.current = true;
        }
        // KHÔNG có timeout - chờ đến khi user bấm Send
      }
      // KHÔNG gửi typing_stop khi xóa text - chỉ gửi khi bấm Send
    }
  };

  const handleFileUploaded = (fileData) => {
    setAttachments((prev) => [...prev, fileData]);
  };

  const handleRemoveAttachment = (index) => {
    setAttachments((prev) => prev.filter((_, i) => i !== index));
  };

  const handleSubmit = async (e) => {
    if (e) {
      e.preventDefault();
      e.stopPropagation();
    }
    
    console.log('=== handleSubmit called ===');
    console.log('message state:', message);
    console.log('attachments state:', attachments);
    
    // Lưu giá trị message TRƯỚC khi làm gì khác
    const currentMessage = message;
    const currentAttachments = [...attachments];
    const trimmedMessage = currentMessage.trim();
    
    console.log('trimmedMessage:', trimmedMessage);
    console.log('trimmedMessage length:', trimmedMessage.length);
    
    // Prevent duplicate submissions
    if (isSending) {
      console.log('Already sending, ignoring duplicate submit');
      return;
    }
    
    // Validate có content hoặc attachments
    if (!trimmedMessage && currentAttachments.length === 0) {
      console.log('Empty message and no attachments, ignoring');
      return;
    }
    
    // Check disabled
    if (disabled) {
      return;
    }
    
    // Prevent sending same message twice in quick succession
    if (trimmedMessage === lastSentMessageRef.current && currentAttachments.length === 0) {
      console.log('Duplicate message detected, ignoring');
      return;
    }
    
    // Set sending state
    setIsSending(true);
    lastSentMessageRef.current = trimmedMessage;
    
    // Clear form NGAY sau khi lưu giá trị
    setMessage('');
    setAttachments([]);
    
    // Stop typing indicator khi bấm Send
    if (isTypingRef.current && onTypingStop) {
      onTypingStop();
      isTypingRef.current = false;
    }
    
    try {
      // Gửi với giá trị đã lưu
      await onSendMessage(trimmedMessage, currentAttachments);
      
      // Reset last sent message sau 500ms
      setTimeout(() => {
        lastSentMessageRef.current = '';
      }, 500);
    } catch (error) {
      console.error('Error sending message:', error);
      // Khôi phục message nếu gửi thất bại
      setMessage(currentMessage);
      setAttachments(currentAttachments);
    } finally {
      // Reset sending state
      setIsSending(false);
    }
  };

  const handleKeyDown = (e) => {
    // Chỉ handle Enter key, không phải Shift+Enter
    // Và KHÔNG handle khi đang compose IME (gõ tiếng Việt)
    if (e.key === 'Enter' && !e.shiftKey && !isComposingRef.current) {
      e.preventDefault();
      e.stopPropagation();
      // Gọi handleSubmit trực tiếp để tránh form submit
      handleSubmit(e);
    }
  };

  // Handle IME composition (Vietnamese, Chinese, Japanese input)
  const handleCompositionStart = () => {
    isComposingRef.current = true;
  };

  const handleCompositionEnd = () => {
    isComposingRef.current = false;
  };

  return (
    <div className="message-input-wrapper">
      {attachments.length > 0 && (
        <div className="attachment-preview">
          <div className="preview-header">
            <span className="preview-title">📎 Đính kèm ({attachments.length})</span>
            <button 
              type="button" 
              className="btn-clear-all"
              onClick={() => setAttachments([])}
            >
              Xóa tất cả
            </button>
          </div>
          <div className="preview-items">
            {attachments.map((attachment, index) => (
              <div key={index} className="attachment-item">
                {attachment.fileType === 'image' ? (
                  <img 
                    src={fileAPI.getFileURL(attachment.url)} 
                    alt={attachment.filename}
                    className="preview-image"
                  />
                ) : (
                  <div className="file-item">
                    <div className="file-icon">📄</div>
                    <span className="file-name">{attachment.filename}</span>
                    <span className="file-size">
                      {(attachment.fileSize / 1024).toFixed(1)} KB
                    </span>
                  </div>
                )}
                <button
                  type="button"
                  className="btn-remove-attachment"
                  onClick={() => handleRemoveAttachment(index)}
                  title="Xóa file"
                >
                  ✕
                </button>
              </div>
            ))}
          </div>
        </div>
      )}
      
      <form className="message-input" onSubmit={handleSubmit}>
        <FilePicker
          onFileUploaded={handleFileUploaded}
          disabled={disabled}
        />
        
        <input
          type="text"
          value={message}
          onChange={handleChange}
          onKeyDown={handleKeyDown}
          onCompositionStart={handleCompositionStart}
          onCompositionEnd={handleCompositionEnd}
          placeholder={disabled ? 'Đang kết nối...' : 'Nhập tin nhắn...'}
          disabled={disabled}
          maxLength={500}
          autoComplete="off"
        />
        
        <button type="submit" disabled={(!message.trim() && attachments.length === 0) || disabled || isSending}>
          {isSending ? (
            <div className="spinner">⏳</div>
          ) : (
            <svg
              width="24"
              height="24"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <line x1="22" y1="2" x2="11" y2="13"></line>
              <polygon points="22 2 15 22 11 13 2 9 22 2"></polygon>
            </svg>
          )}
        </button>
      </form>
    </div>
  );
};

export default MessageInput;
