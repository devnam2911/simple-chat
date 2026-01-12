import React, { useState } from 'react';
import { useRoom } from '../../contexts/RoomContext';
import './CreateRoomModal.css';

/**
 * Modal để tạo room mới
 */
const CreateRoomModal = ({ onClose }) => {
  const { createRoom } = useRoom();
  const [formData, setFormData] = useState({
    name: '',
    description: '',
    type: 'public',
  });
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
    setError('');
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!formData.name.trim()) {
      setError('Tên phòng là bắt buộc');
      return;
    }

    setIsSubmitting(true);
    setError('');

    try {
      await createRoom(formData.name, formData.description, formData.type);
      onClose();
    } catch (err) {
      setError(err.message || 'Không thể tạo phòng');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal-content" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <h3>➕ Tạo phòng mới</h3>
          <button className="btn-close" onClick={onClose}>
            ✕
          </button>
        </div>

        <form onSubmit={handleSubmit} className="modal-body">
          <div className="form-group">
            <label htmlFor="name">Tên phòng *</label>
            <input
              type="text"
              id="name"
              name="name"
              value={formData.name}
              onChange={handleChange}
              placeholder="Nhập tên phòng"
              required
              maxLength="50"
              autoFocus
            />
          </div>

          <div className="form-group">
            <label htmlFor="description">Mô tả</label>
            <textarea
              id="description"
              name="description"
              value={formData.description}
              onChange={handleChange}
              placeholder="Mô tả ngắn gọn về phòng (tùy chọn)"
              maxLength="200"
              rows="3"
            />
          </div>

          <div className="form-group">
            <label htmlFor="type">Loại phòng</label>
            <select
              id="type"
              name="type"
              value={formData.type}
              onChange={handleChange}
            >
              <option value="public">🌐 Công khai - Ai cũng có thể tham gia</option>
              <option value="private">🔒 Riêng tư - Chỉ theo mời</option>
            </select>
          </div>

          {error && (
            <div className="error-message">
              {error}
            </div>
          )}

          <div className="modal-footer">
            <button
              type="button"
              className="btn-secondary"
              onClick={onClose}
              disabled={isSubmitting}
            >
              Hủy
            </button>
            <button
              type="submit"
              className="btn-primary"
              disabled={isSubmitting}
            >
              {isSubmitting ? 'Đang tạo...' : 'Tạo phòng'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default CreateRoomModal;
