import React from 'react';
import './TypingIndicator.css';

/**
 * Component hiển thị users đang typing
 */
const TypingIndicator = ({ typingUsers = [] }) => {
  if (typingUsers.length === 0) {
    return null;
  }

  const getTypingText = () => {
    if (typingUsers.length === 1) {
      return `${typingUsers[0]} đang nhập...`;
    } else if (typingUsers.length === 2) {
      return `${typingUsers[0]} và ${typingUsers[1]} đang nhập...`;
    } else {
      return `${typingUsers[0]} và ${typingUsers.length - 1} người khác đang nhập...`;
    }
  };

  return (
    <div className="typing-indicator">
      <div className="typing-dots">
        <span></span>
        <span></span>
        <span></span>
      </div>
      <span className="typing-text">{getTypingText()}</span>
    </div>
  );
};

export default TypingIndicator;
