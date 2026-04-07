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
        <h2 style={{ fontSize: 16, margin: 0 }}>Slice Consulting</h2>
      </div>

      <div style={{ flex: 1, overflowY: 'auto', padding: '8px 12px' }}>
        {user && (
          <>
            <div style={{ fontSize: 11, fontWeight: 700, color: '#999', textTransform: 'uppercase', marginTop: 8, marginBottom: 4 }}>
              My Vault
            </div>
            <FileTree
              rootPath={`users/${user.id}/wiki`}
              label="Wiki"
              onSelect={onSelectFile}
              selectedPath={selectedFile}
            />
            <FileTree
              rootPath={`users/${user.id}/raw`}
              label="Sources"
              onSelect={onSelectFile}
              selectedPath={selectedFile}
            />
            <FileTree
              rootPath={`users/${user.id}/output`}
              label="Output"
              onSelect={onSelectFile}
              selectedPath={selectedFile}
            />
          </>
        )}

        <div style={{ fontSize: 11, fontWeight: 700, color: '#999', textTransform: 'uppercase', marginTop: 16, marginBottom: 4 }}>
          Shared Spaces
        </div>
        <FileTree
          rootPath="shared"
          label="All Spaces"
          onSelect={onSelectFile}
          selectedPath={selectedFile}
        />
      </div>

      <div style={{
        padding: 12,
        borderTop: '1px solid #e0e0e0',
        fontSize: 13,
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
      }}>
        <span>{user?.email}</span>
        <button
          onClick={logout}
          style={{
            background: 'none',
            border: 'none',
            color: '#888',
            cursor: 'pointer',
            fontSize: 13,
          }}
        >
          Logout
        </button>
      </div>
    </aside>
  )
}
