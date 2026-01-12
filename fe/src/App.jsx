import { AuthProvider, useAuth } from './contexts/AuthContext'
import { RoomProvider } from './contexts/RoomContext'
import { EncryptionProvider } from './contexts/EncryptionContext'
import AuthForm from './components/Auth/AuthForm'
import ChatBox from './components/ChatBox'

function AppContent() {
  const { isAuthenticated, loading } = useAuth();

  if (loading) {
    return (
      <div style={{
        display: 'flex',
        justifyContent: 'center',
        alignItems: 'center',
        height: '100vh',
        background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
        color: 'white',
        fontSize: '18px'
      }}>
        Đang tải...
      </div>
    );
  }

  return isAuthenticated ? (
    <EncryptionProvider>
      <RoomProvider>
        <ChatBox />
      </RoomProvider>
    </EncryptionProvider>
  ) : (
    <AuthForm />
  );
}

function App() {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  );
}

export default App
