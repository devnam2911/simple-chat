/**
 * Crypto Service - End-to-End Encryption
 * Sử dụng Web Crypto API với AES-GCM
 */

const ALGORITHM = 'AES-GCM';
const KEY_LENGTH = 256;
const IV_LENGTH = 12; // 96 bits for GCM

/**
 * Generate encryption key
 */
export async function generateKey() {
  try {
    const key = await window.crypto.subtle.generateKey(
      {
        name: ALGORITHM,
        length: KEY_LENGTH,
      },
      true, // extractable
      ['encrypt', 'decrypt']
    );
    return key;
  } catch (error) {
    console.error('Error generating key:', error);
    throw error;
  }
}

/**
 * Export key to base64 string để lưu trữ
 */
export async function exportKey(key) {
  try {
    const exported = await window.crypto.subtle.exportKey('raw', key);
    return arrayBufferToBase64(exported);
  } catch (error) {
    console.error('Error exporting key:', error);
    throw error;
  }
}

/**
 * Import key từ base64 string
 */
export async function importKey(keyString) {
  try {
    const keyData = base64ToArrayBuffer(keyString);
    const key = await window.crypto.subtle.importKey(
      'raw',
      keyData,
      {
        name: ALGORITHM,
        length: KEY_LENGTH,
      },
      true,
      ['encrypt', 'decrypt']
    );
    return key;
  } catch (error) {
    console.error('Error importing key:', error);
    throw error;
  }
}

/**
 * Encrypt text
 */
export async function encryptText(text, key) {
  try {
    // Generate random IV
    const iv = window.crypto.getRandomValues(new Uint8Array(IV_LENGTH));
    
    // Encode text to bytes
    const encoder = new TextEncoder();
    const data = encoder.encode(text);
    
    // Encrypt
    const encrypted = await window.crypto.subtle.encrypt(
      {
        name: ALGORITHM,
        iv: iv,
      },
      key,
      data
    );
    
    // Combine IV + encrypted data
    const combined = new Uint8Array(iv.length + encrypted.byteLength);
    combined.set(iv);
    combined.set(new Uint8Array(encrypted), iv.length);
    
    // Return as base64
    return arrayBufferToBase64(combined.buffer);
  } catch (error) {
    console.error('Error encrypting:', error);
    throw error;
  }
}

/**
 * Decrypt text
 */
export async function decryptText(encryptedBase64, key) {
  try {
    // Decode from base64
    const combined = base64ToArrayBuffer(encryptedBase64);
    
    // Extract IV and encrypted data
    const iv = combined.slice(0, IV_LENGTH);
    const data = combined.slice(IV_LENGTH);
    
    // Decrypt
    const decrypted = await window.crypto.subtle.decrypt(
      {
        name: ALGORITHM,
        iv: iv,
      },
      key,
      data
    );
    
    // Decode bytes to text
    const decoder = new TextDecoder();
    return decoder.decode(decrypted);
  } catch (error) {
    console.error('Error decrypting:', error);
    // Return error indicator instead of throwing
    return '[Không thể giải mã tin nhắn]';
  }
}

/**
 * Generate room-specific key từ password/passphrase
 */
export async function deriveKeyFromPassword(password, salt) {
  try {
    const encoder = new TextEncoder();
    const passwordKey = await window.crypto.subtle.importKey(
      'raw',
      encoder.encode(password),
      { name: 'PBKDF2' },
      false,
      ['deriveBits', 'deriveKey']
    );
    
    const key = await window.crypto.subtle.deriveKey(
      {
        name: 'PBKDF2',
        salt: encoder.encode(salt),
        iterations: 100000,
        hash: 'SHA-256',
      },
      passwordKey,
      {
        name: ALGORITHM,
        length: KEY_LENGTH,
      },
      true,
      ['encrypt', 'decrypt']
    );
    
    return key;
  } catch (error) {
    console.error('Error deriving key:', error);
    throw error;
  }
}

/**
 * Helper: ArrayBuffer to Base64
 */
function arrayBufferToBase64(buffer) {
  const bytes = new Uint8Array(buffer);
  let binary = '';
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i]);
  }
  return window.btoa(binary);
}

/**
 * Helper: Base64 to ArrayBuffer
 */
function base64ToArrayBuffer(base64) {
  const binary = window.atob(base64);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes.buffer;
}

/**
 * Check if encryption is supported
 */
export function isEncryptionSupported() {
  return !!(window.crypto && window.crypto.subtle);
}
