import { useAuth } from '../auth/AuthProvider'
import { FileTree } from './FileTree'

interface SidebarProps {
  onSelectFile: (path: string) => void
  selectedFile: string | null
}

export function Sidebar({ onSelectFile, selectedFile }: SidebarProps) {
  const { user, logout } = useAuth()

  return (
    <aside style={{
      width: 260,
      borderRight: '1px solid #e0e0e0',
      display: 'flex',
      flexDirection: 'column',
      height: '100vh',
    }}>
      <div style={{ padding: 16, borderBottom: '1px solid #e0e0e0' }}>
        <h2 style={{ fontSize: 16, marginBottom: 4 }}>Slice Consulting</h2>
      </div>

      <div style={{ flex: 1, overflowY: 'auto', padding: 12 }}>
        <div style={{ marginBottom: 20 }}>
          <h3 style={{ fontSize: 12, textTransform: 'uppercase', color: '#888', marginBottom: 8, letterSpacing: 0.5 }}>
            My Vault
          </h3>
          <FileTree root="vault" onSelectFile={onSelectFile} selectedFile={selectedFile} />
        </div>

        <div>
          <h3 style={{ fontSize: 12, textTransform: 'uppercase', color: '#888', marginBottom: 8, letterSpacing: 0.5 }}>
            Shared Spaces
          </h3>
          <FileTree root="shared" onSelectFile={onSelectFile} selectedFile={selectedFile} />
        </div>
      </div>

      {user && (
        <div style={{
          padding: 12,
          borderTop: '1px solid #e0e0e0',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
        }}>
          <div style={{ fontSize: 13 }}>
            <div style={{ fontWeight: 500 }}>{user.name}</div>
            <div style={{ color: '#888', fontSize: 11 }}>{user.email}</div>
          </div>
          <button
            onClick={logout}
            style={{
              padding: '4px 8px',
              fontSize: 12,
              border: '1px solid #ddd',
              borderRadius: 4,
              background: '#fff',
              cursor: 'pointer',
            }}
          >
            Logout
          </button>
        </div>
      )}
    </aside>
  )
}
