import { useState, useEffect, useCallback, useRef } from 'react'
import { useAuth } from '../auth/AuthProvider'
import { FileTree } from './FileTree'
import { TokensPanel } from '../settings/TokensPanel'
import { EKBMark, EKBWordmark } from '../brand/EKBLogo'
import './sidebar.css'
import { searchFiles, listFiles, createFile, deleteFile, renameFile, type SearchResult } from '../api/client'
import type { FileEntry } from '../types'

interface SidebarProps {
  onSelectFile: (path: string) => void
  selectedFile: string | null
  rootPath: string
  title: string
}

export function Sidebar({ onSelectFile, selectedFile, rootPath, title }: SidebarProps) {
  const { user, logout } = useAuth()
  const [searchQuery, setSearchQuery] = useState('')
  const [searchResults, setSearchResults] = useState<SearchResult[]>([])
  const [searching, setSearching] = useState(false)
  const [categories, setCategories] = useState<FileEntry[]>([])
  const [showNewCategory, setShowNewCategory] = useState(false)
  const [newCategoryName, setNewCategoryName] = useState('')
  const [editingCategory, setEditingCategory] = useState<string | null>(null)
  const [editName, setEditName] = useState('')
  const [showTokens, setShowTokens] = useState(false)

  const refreshCategories = useCallback(() => {
    listFiles(rootPath).then(entries => {
      setCategories(entries.filter(e => e.is_dir))
    }).catch(() => {})
  }, [rootPath])

  useEffect(() => { refreshCategories() }, [refreshCategories])

  useEffect(() => {
    function tick() {
      if (document.visibilityState !== 'visible') return
      refreshCategories()
      window.dispatchEvent(new CustomEvent('slice:refresh-tree'))
    }
    const interval = setInterval(tick, 5000)
    window.addEventListener('focus', tick)
    document.addEventListener('visibilitychange', tick)
    return () => {
      clearInterval(interval)
      window.removeEventListener('focus', tick)
      document.removeEventListener('visibilitychange', tick)
    }
  }, [refreshCategories])

  async function handleSearch(query: string) {
    setSearchQuery(query)
    if (query.length < 2) {
      setSearchResults([])
      return
    }
    setSearching(true)
    try {
      const results = await searchFiles(query, rootPath)
      setSearchResults(results)
    } catch {
      setSearchResults([])
    } finally {
      setSearching(false)
    }
  }

  async function handleCreateCategory() {
    if (!newCategoryName.trim()) return
    try {
      await createFile(`${rootPath}/${newCategoryName.trim()}/.gitkeep`, '')
      setNewCategoryName('')
      setShowNewCategory(false)
      refreshCategories()
    } catch (err) {
      console.error('Failed to create category:', err)
    }
  }

  async function handleDeleteCategory(path: string, name: string) {
    if (!confirm(`Delete "${name}" and all its contents?`)) return
    try {
      await deleteFile(path)
      refreshCategories()
    } catch (err) {
      console.error('Failed to delete category:', err)
    }
  }

  async function handleRenameCategory(oldPath: string, newName: string) {
    if (!newName.trim()) return
    const newPath = `${rootPath}/${newName.trim()}`
    if (newPath === oldPath) {
      setEditingCategory(null)
      return
    }
    try {
      await renameFile(oldPath, newPath)
      setEditingCategory(null)
      refreshCategories()
    } catch (err) {
      console.error('Failed to rename category:', err)
    }
  }

  const [searchFocused, setSearchFocused] = useState(false)

  return (
    <aside style={{
      width: 280,
      borderRight: '1px solid #E1E8E9',
      display: 'flex',
      flexDirection: 'column',
      height: '100vh',
      background: '#F6F8F8',
    }}>
      {/* Logo */}
      <div style={{
        padding: '18px 18px 14px',
        borderBottom: '1px solid #E1E8E9',
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <EKBMark size={32} />
          <EKBWordmark compact />
        </div>
      </div>

      {/* Search */}
      <div style={{ padding: '12px 14px', borderBottom: '1px solid #E1E8E9' }}>
        <div style={{
          position: 'relative',
          borderRadius: 10,
          border: `1px solid ${searchFocused ? '#8FCBBD' : '#E1E8E9'}`,
          background: '#fff',
          transition: 'all 0.2s ease',
          boxShadow: searchFocused ? '0 0 0 3px rgba(23, 123, 112, 0.15)' : 'none',
        }}>
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke={searchFocused ? '#12655D' : '#94a3b8'} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{ position: 'absolute', left: 10, top: 9, transition: 'stroke 0.2s' }}>
            <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
          </svg>
          <input
            type="text"
            placeholder="Search files..."
            value={searchQuery}
            onChange={e => handleSearch(e.target.value)}
            onFocus={() => setSearchFocused(true)}
            onBlur={() => setSearchFocused(false)}
            style={{
              width: '100%',
              padding: '8px 10px 8px 32px',
              fontSize: 13,
              border: 'none',
              borderRadius: 10,
              background: 'transparent',
              outline: 'none',
              color: '#1e293b',
            }}
          />
        </div>
      </div>

      {/* Content */}
      <div style={{ flex: 1, overflowY: 'auto', padding: '10px 10px' }}>
        {searchQuery.length >= 2 && (
          <div style={{ marginBottom: 8 }}>
            {searching && (
              <div style={{ fontSize: 12, color: '#94a3b8', padding: '8px 8px', animation: 'pulse 1.5s infinite' }}>Searching...</div>
            )}
            {!searching && searchResults.length === 0 && (
              <div style={{ fontSize: 12, color: '#94a3b8', padding: '8px 8px' }}>No results found</div>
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
                  padding: '10px 12px',
                  cursor: 'pointer',
                  borderRadius: 8,
                  marginBottom: 2,
                  transition: 'all 0.15s ease',
                }}
                onMouseEnter={e => { e.currentTarget.style.background = '#EDF6F2' }}
                onMouseLeave={e => { e.currentTarget.style.background = 'transparent' }}
              >
                <div style={{ fontSize: 13, fontWeight: 500, color: '#0B0B0B', marginBottom: 3 }}>
                  {result.path.split('/').pop()}
                </div>
                <div style={{ fontSize: 11, color: '#64748b', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                  {result.snippet}
                </div>
              </div>
            ))}
          </div>
        )}

        {searchQuery.length < 2 && (
          <>
            <CategoryHeader
              title={title}
              onAdd={() => setShowNewCategory(true)}
            />

            {showNewCategory && (
              <NewCategoryInput
                value={newCategoryName}
                onChange={setNewCategoryName}
                onSubmit={handleCreateCategory}
                onCancel={() => { setShowNewCategory(false); setNewCategoryName('') }}
              />
            )}

            {categories.map(cat => (
              <CategoryItem
                key={cat.path}
                entry={cat}
                editing={editingCategory === cat.path}
                editName={editName}
                onStartRename={() => { setEditingCategory(cat.path); setEditName(cat.name) }}
                onEditNameChange={setEditName}
                onFinishRename={(newName) => handleRenameCategory(cat.path, newName)}
                onCancelRename={() => setEditingCategory(null)}
                onDelete={() => handleDeleteCategory(cat.path, cat.name)}
                onSelect={onSelectFile}
                selectedPath={selectedFile}
              />
            ))}
          </>
        )}
      </div>

      {/* Footer */}
      <div style={{
        padding: '14px 18px',
        borderTop: '1px solid #E1E8E9',
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div style={{
            width: 24,
            height: 24,
            borderRadius: '50%',
            background: 'linear-gradient(135deg, #E7F4EE 0%, #8FCBBD 100%)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            fontSize: 11,
            fontWeight: 600,
            color: '#10564F',
          }}>
            {user?.email?.charAt(0).toUpperCase() || 'U'}
          </div>
          <span style={{ color: '#64748b', fontSize: 12, fontWeight: 500 }}>
            {user?.email?.split('@')[0] || 'user'}
          </span>
        </div>
        <div style={{ display: 'flex', gap: 4 }}>
          <button
            onClick={() => setShowTokens(true)}
            title="API tokens"
            style={{
              background: 'none', border: 'none', color: '#94a3b8',
              cursor: 'pointer', padding: '4px 6px', borderRadius: 6,
              display: 'flex', alignItems: 'center',
            }}
            onMouseEnter={e => { e.currentTarget.style.color = '#12655D'; e.currentTarget.style.background = '#E7F4EE' }}
            onMouseLeave={e => { e.currentTarget.style.color = '#94a3b8'; e.currentTarget.style.background = 'none' }}
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"/>
            </svg>
          </button>
          <button
            onClick={logout}
            style={{
              background: 'none',
              border: 'none',
              color: '#94a3b8',
              cursor: 'pointer',
              fontSize: 11,
              fontWeight: 500,
              padding: '4px 8px',
              borderRadius: 6,
              transition: 'all 0.15s ease',
            }}
            onMouseEnter={e => { e.currentTarget.style.color = '#ef4444'; e.currentTarget.style.background = '#fef2f2' }}
            onMouseLeave={e => { e.currentTarget.style.color = '#94a3b8'; e.currentTarget.style.background = 'none' }}
          >
            Sign out
          </button>
        </div>
      </div>
      {showTokens && <TokensPanel onClose={() => setShowTokens(false)} />}
    </aside>
  )
}

function CategoryHeader({ title, onAdd }: { title: string; onAdd: () => void }) {
  const [hovered, setHovered] = useState(false)
  return (
    <div
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        fontSize: 10,
        fontWeight: 600,
        color: '#94a3b8',
        textTransform: 'uppercase',
        letterSpacing: '0.08em',
        padding: '12px 10px 6px',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
      }}
    >
      <span>{title}</span>
      {hovered && (
        <span
          title="New category"
          onClick={onAdd}
          style={{
            cursor: 'pointer',
            display: 'inline-flex',
            alignItems: 'center',
            justifyContent: 'center',
            width: 18,
            height: 18,
            borderRadius: 5,
            color: '#94a3b8',
            transition: 'all 0.15s ease',
          }}
          onMouseEnter={e => { e.currentTarget.style.color = '#12655D'; e.currentTarget.style.background = '#E7F4EE' }}
          onMouseLeave={e => { e.currentTarget.style.color = '#94a3b8'; e.currentTarget.style.background = 'transparent' }}
        >
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
            <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
          </svg>
        </span>
      )}
    </div>
  )
}

function CategoryItem({
  entry,
  editing,
  editName,
  onStartRename,
  onEditNameChange,
  onFinishRename,
  onCancelRename,
  onDelete,
  onSelect,
  selectedPath,
}: {
  entry: FileEntry
  editing: boolean
  editName: string
  onStartRename: () => void
  onEditNameChange: (v: string) => void
  onFinishRename: (name: string) => void
  onCancelRename: () => void
  onDelete: () => void
  onSelect: (path: string) => void
  selectedPath: string | null
}) {
  const renameRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!editing) return
    function handleClickOutside(e: MouseEvent) {
      if (renameRef.current && !renameRef.current.contains(e.target as Node)) {
        onCancelRename()
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [editing, onCancelRename])

  if (editing) {
    return (
      <div ref={renameRef} style={{ padding: '2px 8px', marginBottom: 2 }}>
        <input
          autoFocus
          value={editName}
          onChange={e => onEditNameChange(e.target.value)}
          onKeyDown={e => {
            if (e.key === 'Enter') onFinishRename(editName)
            if (e.key === 'Escape') onCancelRename()
          }}
          style={{
            width: '100%',
            fontSize: 13,
            fontWeight: 500,
            padding: '5px 10px',
            border: '1px solid #8FCBBD',
            borderRadius: 8,
            outline: 'none',
            background: '#fff',
            boxShadow: '0 0 0 3px rgba(23,123,112,0.15)',
            color: '#0B0B0B',
          }}
        />
      </div>
    )
  }

  const categoryActions = (
    <>
      <MiniIconButton
        title="Rename"
        onClick={(e) => { e.stopPropagation(); onStartRename() }}
      >
        <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/>
          <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/>
        </svg>
      </MiniIconButton>
      <MiniIconButton
        title="Delete"
        onClick={(e) => { e.stopPropagation(); onDelete() }}
        danger
      >
        <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
        </svg>
      </MiniIconButton>
    </>
  )

  return (
    <FileTree
      rootPath={entry.path}
      label={entry.name}
      onSelect={onSelect}
      selectedPath={selectedPath}
      allowIngest
      extraActions={categoryActions}
    />
  )
}

function MiniIconButton({
  children,
  onClick,
  title,
  danger,
}: {
  children: React.ReactNode
  onClick: (e: React.MouseEvent) => void
  title: string
  danger?: boolean
}) {
  return (
    <span
      className={`slice-icon-btn slice-icon-btn--mini${danger ? ' slice-icon-btn--danger' : ''}`}
      data-tip={title}
      onClick={onClick}
    >
      {children}
    </span>
  )
}

function NewCategoryInput({
  value,
  onChange,
  onSubmit,
  onCancel,
}: {
  value: string
  onChange: (v: string) => void
  onSubmit: () => void
  onCancel: () => void
}) {
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    function handleClickOutside(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        onCancel()
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [onCancel])

  return (
    <div ref={ref} style={{ padding: '4px 10px', marginBottom: 4 }}>
      <input
        autoFocus
        value={value}
        onChange={e => onChange(e.target.value)}
        onKeyDown={e => {
          if (e.key === 'Enter') onSubmit()
          if (e.key === 'Escape') onCancel()
        }}
        placeholder="Category name"
        style={{
          width: '100%',
          fontSize: 13,
          padding: '6px 10px',
          border: '1px solid #8FCBBD',
          borderRadius: 8,
          outline: 'none',
          background: '#fff',
          boxShadow: '0 0 0 3px rgba(23,123,112,0.15)',
          color: '#0B0B0B',
        }}
      />
    </div>
  )
}

