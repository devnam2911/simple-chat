import React, { useState } from 'react';
import { useRoom } from '../../contexts/RoomContext';
import CreateRoomModal from './CreateRoomModal';
import './RoomList.css';

/**
 * Component hiển thị danh sách rooms
 */
const RoomList = () => {
  const { rooms, currentRoom, selectRoom, clearRoom, leaveRoom, loadPublicRooms, publicRooms } = useRoom();
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showBrowseRooms, setShowBrowseRooms] = useState(false);

  const handleRoomClick = (room) => {
    selectRoom(room);
  };

  const handleGeneralChat = () => {
    clearRoom();
  };

  const handleLeaveRoom = async (e, room) => {
    e.stopPropagation(); // Không trigger room click
    
    if (window.confirm(`Bạn có chắc muốn rời khỏi phòng "${room.name}"?`)) {
      try {
        await leaveRoom(room.id);
      } catch (error) {
        alert('Không thể rời phòng: ' + error.message);
      }
    }
  };

  const handleBrowseRooms = async () => {
    setShowBrowseRooms(true);
    await loadPublicRooms();
  };

  return (
    <div className="room-list">
      <div className="room-list-header">
        <h3>💬 Danh sách phòng</h3>
        <div className="room-actions">
          <button
            className="btn-icon"
            onClick={() => setShowCreateModal(true)}
            title="Tạo phòng mới"
          >
            ➕
          </button>
          <button
            className="btn-icon"
            onClick={handleBrowseRooms}
            title="Duyệt phòng công khai"
          >
            🔍
          </button>
        </div>
      </div>

      <div className="room-items">
        {/* General Chat */}
        <div
          className={`room-item ${!currentRoom ? 'active' : ''}`}
          onClick={handleGeneralChat}
        >
          <div className="room-icon">🌐</div>
          <div className="room-info">
            <div className="room-name">General Chat</div>
            <div className="room-description">Chat chung cho mọi người</div>
          </div>
        </div>

        {/* User's Rooms */}
        {rooms.length === 0 ? (
          <div className="empty-rooms">
            <p>Bạn chưa tham gia phòng nào</p>
            <button
              className="btn-small"
              onClick={() => setShowCreateModal(true)}
            >
              Tạo phòng mới
            </button>
          </div>
        ) : (
          rooms.map((room) => (
            <div
              key={room.id}
              className={`room-item ${currentRoom?.id === room.id ? 'active' : ''}`}
              onClick={() => handleRoomClick(room)}
            >
              <div className="room-icon">
                {room.type === 'private' ? '🔒' : '🏠'}
              </div>
              <div className="room-info">
                <div className="room-name">{room.name}</div>
                {room.description && (
                  <div className="room-description">{room.description}</div>
                )}
                <div className="room-meta">
                  {room.memberCount} thành viên
                </div>
              </div>
              <button
                className="btn-leave"
                onClick={(e) => handleLeaveRoom(e, room)}
                title="Rời phòng"
              >
                ✕
              </button>
            </div>
          ))
        )}
      </div>

      {/* Create Room Modal */}
      {showCreateModal && (
        <CreateRoomModal onClose={() => setShowCreateModal(false)} />
      )}

      {/* Browse Public Rooms Modal */}
      {showBrowseRooms && (
        <BrowseRoomsModal
          rooms={publicRooms}
          onClose={() => setShowBrowseRooms(false)}
        />
      )}
    </div>
  );
};

/**
 * Modal để browse public rooms
 */
const BrowseRoomsModal = ({ rooms, onClose }) => {
  const { joinRoom } = useRoom();
  const [joining, setJoining] = useState(null);

  const handleJoinRoom = async (room) => {
    setJoining(room.id);
    try {
      await joinRoom(room.id);
      alert(`Đã tham gia phòng "${room.name}"!`);
      onClose();
    } catch (error) {
      alert('Không thể tham gia phòng: ' + error.message);
    } finally {
      setJoining(null);
    }
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal-content" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <h3>🔍 Duyệt phòng công khai</h3>
          <button className="btn-close" onClick={onClose}>
            ✕
          </button>
        </div>

        <div className="modal-body">
          {rooms.length === 0 ? (
            <div className="empty-state">
              <p>Không có phòng công khai nào</p>
            </div>
          ) : (
            <div className="browse-rooms-list">
              {rooms.map((room) => (
                <div key={room.id} className="browse-room-item">
                  <div className="room-icon">🏠</div>
                  <div className="room-info">
                    <div className="room-name">{room.name}</div>
                    {room.description && (
                      <div className="room-description">{room.description}</div>
                    )}
                    <div className="room-meta">
                      {room.memberCount} thành viên
                    </div>
                  </div>
                  <button
                    className="btn-primary-small"
                    onClick={() => handleJoinRoom(room)}
                    disabled={joining === room.id}
                  >
                    {joining === room.id ? 'Đang tham gia...' : 'Tham gia'}
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default RoomList;
