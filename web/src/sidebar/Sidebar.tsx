import { useState } from 'react'
import { useAuth } from '../auth/AuthProvider'
import { FileTree } from './FileTree'
import { searchFiles, type SearchResult } from '../api/client'

interface SidebarProps {
  onSelectFile: (path: string) => void
  selectedFile: string | null
}

export function Sidebar({ onSelectFile, selectedFile }: SidebarProps) {
  const { user, logout } = useAuth()
  const [searchQuery, setSearchQuery] = useState('')
  const [searchResults, setSearchResults] = useState<SearchResult[]>([])
  const [searching, setSearching] = useState(false)

  async function handleSearch(query: string) {
    setSearchQuery(query)
    if (query.length < 2) {
      setSearchResults([])
      return
    }
    setSearching(true)
    try {
      const results = await searchFiles(query)
      setSearchResults(results)
    } catch {
      setSearchResults([])
    } finally {
      setSearching(false)
    }
  }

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

      <div style={{ padding: '8px 12px', borderBottom: '1px solid #e0e0e0' }}>
        <input
          type="text"
          placeholder="Search..."
          value={searchQuery}
          onChange={e => handleSearch(e.target.value)}
          style={{
            width: '100%',
            padding: '6px 8px',
            fontSize: 13,
            border: '1px solid #ddd',
            borderRadius: 4,
            boxSizing: 'border-box',
            outline: 'none',
          }}
        />
      </div>

      <div style={{ flex: 1, overflowY: 'auto', padding: '8px 12px' }}>
        {searchQuery.length >= 2 && (
          <div style={{ marginBottom: 8 }}>
            {searching && (
              <div style={{ fontSize: 12, color: '#999', padding: '4px 0' }}>Searching...</div>
            )}
            {!searching && searchResults.length === 0 && (
              <div style={{ fontSize: 12, color: '#999', padding: '4px 0' }}>No results found</div>
            )}
            {!searching && searchResults.map(result => (
              <div
                key={`${result.path}:${result.line}`}
                onClick={() => {
                  onSelectFile(result.path)
                  setSearchQuery('')
                  setSearchResults([])
                }}
                style={{
                  padding: '6px 8px',
                  cursor: 'pointer',
                  borderRadius: 4,
                  marginBottom: 2,
                  background: '#f5f5f5',
                }}
              >
                <div style={{ fontSize: 12, fontWeight: 500, color: '#333', marginBottom: 2 }}>
                  {result.path.split('/').pop()}
                </div>
                <div style={{ fontSize: 11, color: '#666', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                  {result.snippet}
                </div>
              </div>
            ))}
          </div>
        )}

        {searchQuery.length < 2 && (
          <>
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
          </>
        )}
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
