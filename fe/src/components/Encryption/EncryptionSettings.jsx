import React, { useState } from 'react';
import { useEncryption } from '../../contexts/EncryptionContext';
import './EncryptionSettings.css';

/**
 * Component để quản lý encryption settings
 */
const EncryptionSettings = () => {
  const {
    encryptionEnabled,
    isSupported,
    generateAndSaveKey,
    importEncryptionKey,
    enableEncryption,
    disableEncryption,
    exportKey,
    clearEncryptionKey,
  } = useEncryption();

  const [showModal, setShowModal] = useState(false);
  const [mode, setMode] = useState(''); // 'generate', 'import', 'export'
  const [keyInput, setKeyInput] = useState('');
  const [exportedKey, setExportedKey] = useState('');
  const [error, setError] = useState('');

  if (!isSupported) {
    return (
      <div className="encryption-not-supported">
        ⚠️ Trình duyệt không hỗ trợ mã hóa
      </div>
    );
  }

  const handleGenerateKey = async () => {
    try {
      const key = await generateAndSaveKey();
      setExportedKey(key);
      setMode('export');
      setError('');
    } catch (err) {
      setError('Không thể tạo key: ' + err.message);
    }
  };

  const handleImportKey = async () => {
    if (!keyInput.trim()) {
      setError('Vui lòng nhập encryption key');
      return;
    }

    try {
      await importEncryptionKey(keyInput.trim());
      setShowModal(false);
      setKeyInput('');
      setError('');
    } catch (err) {
      setError('Key không hợp lệ');
    }
  };

  const handleExportKey = async () => {
    try {
      const key = await exportKey();
      setExportedKey(key);
      setMode('export');
      setError('');
    } catch (err) {
      setError('Không thể export key: ' + err.message);
    }
  };

  const handleCopyKey = () => {
    navigator.clipboard.writeText(exportedKey);
    alert('Đã copy encryption key!');
  };

  const handleToggleEncryption = () => {
    if (encryptionEnabled) {
      if (window.confirm('Tắt mã hóa? Tin nhắn sẽ được gửi dưới dạng plaintext.')) {
        disableEncryption();
      }
    } else {
      setShowModal(true);
      setMode('choose');
    }
  };

  return (
    <>
      <button
        className={`btn-encryption ${encryptionEnabled ? 'enabled' : 'disabled'}`}
        onClick={handleToggleEncryption}
        title={encryptionEnabled ? 'Mã hóa đang bật' : 'Mã hóa đang tắt'}
      >
        {encryptionEnabled ? '🔒' : '🔓'}
      </button>

      {showModal && (
        <div className="modal-overlay" onClick={() => setShowModal(false)}>
          <div className="modal-content encryption-modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h3>🔐 Cài đặt mã hóa</h3>
              <button className="btn-close" onClick={() => setShowModal(false)}>
                ✕
              </button>
            </div>

            <div className="modal-body">
              {mode === 'choose' && (
                <div className="encryption-options">
                  <button
                    className="encryption-option"
                    onClick={() => {
                      setMode('generate');
                      handleGenerateKey();
                    }}
                  >
                    <div className="option-icon">🔑</div>
                    <div className="option-title">Tạo Key Mới</div>
                    <div className="option-description">
                      Tạo encryption key mới và lưu trên thiết bị này
                    </div>
                  </button>

                  <button
                    className="encryption-option"
                    onClick={() => setMode('import')}
                  >
                    <div className="option-icon">📥</div>
                    <div className="option-title">Import Key</div>
                    <div className="option-description">
                      Nhập key đã có từ thiết bị khác để đọc tin nhắn cũ
                    </div>
                  </button>
                </div>
              )}

              {mode === 'import' && (
                <div className="encryption-import">
                  <p>Nhập encryption key của bạn:</p>
                  <textarea
                    value={keyInput}
                    onChange={(e) => setKeyInput(e.target.value)}
                    placeholder="Paste encryption key here..."
                    rows="4"
                  />
                  {error && <div className="error-message">{error}</div>}
                  <div className="modal-footer">
                    <button className="btn-secondary" onClick={() => setMode('choose')}>
                      Quay lại
                    </button>
                    <button className="btn-primary" onClick={handleImportKey}>
                      Import
                    </button>
                  </div>
                </div>
              )}

              {mode === 'export' && (
                <div className="encryption-export">
                  <p className="success-message">
                    ✅ Encryption key đã được tạo thành công!
                  </p>
                  <p>
                    <strong>Quan trọng:</strong> Lưu key này để sử dụng trên thiết bị khác.
                    Nếu mất key, bạn sẽ không thể đọc được tin nhắn đã mã hóa.
                  </p>
                  <textarea
                    value={exportedKey}
                    readOnly
                    rows="4"
                    onClick={(e) => e.target.select()}
                  />
                  <div className="modal-footer">
                    <button className="btn-secondary" onClick={handleCopyKey}>
                      📋 Copy Key
                    </button>
                    <button className="btn-primary" onClick={() => setShowModal(false)}>
                      Xong
                    </button>
                  </div>
                </div>
              )}

              {mode === 'manage' && (
                <div className="encryption-manage">
                  <div className="encryption-status">
                    <span className="status-dot enabled"></span>
                    <span>Mã hóa đang bật</span>
                  </div>

                  <button className="btn-secondary" onClick={handleExportKey}>
                    📤 Export Key
                  </button>

                  <button
                    className="btn-danger"
                    onClick={() => {
                      if (window.confirm('Xóa encryption key? Bạn sẽ không thể đọc được tin nhắn đã mã hóa.')) {
                        clearEncryptionKey();
                        setShowModal(false);
                      }
                    }}
                  >
                    🗑️ Xóa Key
                  </button>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </>
  );
};

export default EncryptionSettings;
