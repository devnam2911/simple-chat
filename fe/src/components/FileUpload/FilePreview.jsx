import React from 'react';
import { fileAPI } from '../../services/api';
import './FilePreview.css';

/**
 * Component hiển thị file attachments trong message
 */
const FilePreview = ({ attachments }) => {
  if (!attachments || attachments.length === 0) {
    return null;
  }

  const handleDownload = (attachment) => {
    const url = fileAPI.getFileURL(attachment.url);
    window.open(url, '_blank');
  };

  const formatFileSize = (bytes) => {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  };

  return (
    <div className="file-attachments">
      {attachments.map((attachment, index) => (
        <div key={index} className="file-attachment">
          {attachment.fileType === 'image' ? (
            <div className="image-attachment">
              <img
                src={fileAPI.getFileURL(attachment.url)}
                alt={attachment.filename}
                onClick={() => handleDownload(attachment)}
              />
            </div>
          ) : (
            <div className="file-attachment-item" onClick={() => handleDownload(attachment)}>
              <div className="file-icon">
                {getFileIcon(attachment.filename)}
              </div>
              <div className="file-info">
                <div className="file-name">{attachment.filename}</div>
                <div className="file-size">{formatFileSize(attachment.fileSize)}</div>
              </div>
              <div className="file-download-icon">
                ⬇️
              </div>
            </div>
          )}
        </div>
      ))}
    </div>
  );
};

const getFileIcon = (filename) => {
  const ext = filename.split('.').pop().toLowerCase();
  
  const icons = {
    pdf: '📄',
    doc: '📝',
    docx: '📝',
    txt: '📝',
    zip: '📦',
    rar: '📦',
  };

  return icons[ext] || '📎';
};

export default FilePreview;
