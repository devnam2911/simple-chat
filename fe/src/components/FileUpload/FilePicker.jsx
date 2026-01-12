import React, { useRef, useState } from 'react';
import { fileAPI } from '../../services/api';
import { useAuth } from '../../contexts/AuthContext';
import './FilePicker.css';

const MAX_FILE_SIZE = 10 * 1024 * 1024; // 10MB
const ALLOWED_TYPES = {
  images: ['image/jpeg', 'image/png', 'image/gif', 'image/webp'],
  files: ['application/pdf', 'application/msword', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document', 'text/plain', 'application/zip', 'application/x-rar-compressed'],
};

/**
 * Component để chọn và upload file
 */
const FilePicker = ({ onFileUploaded, disabled }) => {
  const { accessToken } = useAuth();
  const fileInputRef = useRef(null);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState('');

  const validateFile = (file) => {
    // Check size
    if (file.size > MAX_FILE_SIZE) {
      return 'File quá lớn. Tối đa 10MB';
    }

    // Check type
    const allAllowedTypes = [...ALLOWED_TYPES.images, ...ALLOWED_TYPES.files];
    if (!allAllowedTypes.includes(file.type)) {
      return 'Định dạng file không được hỗ trợ';
    }

    return null;
  };

  const handleFileSelect = async (e) => {
    const file = e.target.files[0];
    if (!file) return;

    // Validate
    const validationError = validateFile(file);
    if (validationError) {
      setError(validationError);
      setTimeout(() => setError(''), 3000);
      return;
    }

    // Upload
    setUploading(true);
    setError('');

    try {
      const response = await fileAPI.uploadFile(accessToken, file);
      onFileUploaded(response);
    } catch (err) {
      setError(err.message || 'Upload thất bại');
      setTimeout(() => setError(''), 3000);
    } finally {
      setUploading(false);
      // Reset input
      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    }
  };

  const handleButtonClick = () => {
    fileInputRef.current?.click();
  };

  return (
    <div className="file-picker">
      <input
        ref={fileInputRef}
        type="file"
        onChange={handleFileSelect}
        accept=".jpg,.jpeg,.png,.gif,.webp,.pdf,.doc,.docx,.txt,.zip,.rar"
        style={{ display: 'none' }}
        disabled={disabled || uploading}
      />
      
      <button
        type="button"
        className="btn-file-picker"
        onClick={handleButtonClick}
        disabled={disabled || uploading}
        title="Đính kèm file"
      >
        {uploading ? (
          <span className="uploading-icon">⏳</span>
        ) : (
          <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"></path>
          </svg>
        )}
      </button>

      {error && (
        <div className="file-picker-error">
          {error}
        </div>
      )}
    </div>
  );
};

export default FilePicker;
