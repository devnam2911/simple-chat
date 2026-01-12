import React, { createContext, useContext, useState, useEffect } from 'react';
import * as CryptoService from '../services/crypto';

const EncryptionContext = createContext(null);

const ENCRYPTION_KEY_STORAGE = 'chat_encryption_key';
const ENCRYPTION_ENABLED_STORAGE = 'chat_encryption_enabled';

/**
 * EncryptionProvider component
 */
export const EncryptionProvider = ({ children }) => {
  const [encryptionKey, setEncryptionKey] = useState(null);
  const [encryptionEnabled, setEncryptionEnabled] = useState(false);
  const [loading, setLoading] = useState(true);

  // Load encryption key từ localStorage khi mount
  useEffect(() => {
    loadEncryptionKey();
  }, []);

  const loadEncryptionKey = async () => {
    try {
      const savedKey = localStorage.getItem(ENCRYPTION_KEY_STORAGE);
      const enabled = localStorage.getItem(ENCRYPTION_ENABLED_STORAGE) === 'true';

      if (savedKey && enabled) {
        const key = await CryptoService.importKey(savedKey);
        setEncryptionKey(key);
        setEncryptionEnabled(true);
      }
    } catch (error) {
      console.error('Error loading encryption key:', error);
      // Clear invalid key
      localStorage.removeItem(ENCRYPTION_KEY_STORAGE);
      localStorage.removeItem(ENCRYPTION_ENABLED_STORAGE);
    } finally {
      setLoading(false);
    }
  };

  /**
   * Generate và save encryption key mới
   */
  const generateAndSaveKey = async () => {
    try {
      const key = await CryptoService.generateKey();
      const exportedKey = await CryptoService.exportKey(key);

      setEncryptionKey(key);
      setEncryptionEnabled(true);

      localStorage.setItem(ENCRYPTION_KEY_STORAGE, exportedKey);
      localStorage.setItem(ENCRYPTION_ENABLED_STORAGE, 'true');

      return exportedKey;
    } catch (error) {
      console.error('Error generating key:', error);
      throw error;
    }
  };

  /**
   * Import encryption key từ string
   */
  const importEncryptionKey = async (keyString) => {
    try {
      const key = await CryptoService.importKey(keyString);
      setEncryptionKey(key);
      setEncryptionEnabled(true);

      localStorage.setItem(ENCRYPTION_KEY_STORAGE, keyString);
      localStorage.setItem(ENCRYPTION_ENABLED_STORAGE, 'true');
    } catch (error) {
      console.error('Error importing key:', error);
      throw error;
    }
  };

  /**
   * Enable encryption
   */
  const enableEncryption = async () => {
    if (!encryptionKey) {
      await generateAndSaveKey();
    } else {
      setEncryptionEnabled(true);
      localStorage.setItem(ENCRYPTION_ENABLED_STORAGE, 'true');
    }
  };

  /**
   * Disable encryption
   */
  const disableEncryption = () => {
    setEncryptionEnabled(false);
    localStorage.setItem(ENCRYPTION_ENABLED_STORAGE, 'false');
  };

  /**
   * Clear encryption key
   */
  const clearEncryptionKey = () => {
    setEncryptionKey(null);
    setEncryptionEnabled(false);
    localStorage.removeItem(ENCRYPTION_KEY_STORAGE);
    localStorage.removeItem(ENCRYPTION_ENABLED_STORAGE);
  };

  /**
   * Encrypt message - thêm prefix ENC: để nhận biết
   */
  const encryptMessage = async (text) => {
    if (!encryptionEnabled || !encryptionKey) {
      return text; // Không mã hóa
    }

    try {
      const encrypted = await CryptoService.encryptText(text, encryptionKey);
      return `ENC:${encrypted}`; // Thêm prefix để dễ nhận biết
    } catch (error) {
      console.error('Error encrypting message:', error);
      return text; // Fallback: gửi plaintext
    }
  };

  /**
   * Decrypt message - check prefix ENC:
   */
  const decryptMessage = async (encryptedText) => {
    if (!encryptionEnabled || !encryptionKey) {
      return encryptedText; // Không giải mã
    }

    // Check prefix - chỉ decrypt nếu có prefix ENC:
    if (!encryptedText || !encryptedText.startsWith('ENC:')) {
      return encryptedText; // Không phải encrypted message
    }

    try {
      const ciphertext = encryptedText.slice(4); // Bỏ "ENC:"
      return await CryptoService.decryptText(ciphertext, encryptionKey);
    } catch (error) {
      console.error('Error decrypting message:', error);
      return '[Không thể giải mã tin nhắn]';
    }
  };

  /**
   * Export key để share
   */
  const exportKey = async () => {
    if (!encryptionKey) {
      throw new Error('No encryption key available');
    }
    return await CryptoService.exportKey(encryptionKey);
  };

  const value = {
    encryptionKey,
    encryptionEnabled,
    loading,
    isSupported: CryptoService.isEncryptionSupported(),
    generateAndSaveKey,
    importEncryptionKey,
    enableEncryption,
    disableEncryption,
    clearEncryptionKey,
    encryptMessage,
    decryptMessage,
    exportKey,
  };

  return (
    <EncryptionContext.Provider value={value}>
      {children}
    </EncryptionContext.Provider>
  );
};

/**
 * Hook để sử dụng EncryptionContext
 */
export const useEncryption = () => {
  const context = useContext(EncryptionContext);
  if (!context) {
    throw new Error('useEncryption must be used within EncryptionProvider');
  }
  return context;
};
