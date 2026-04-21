import { useState, useEffect, useCallback, useRef } from 'react'
import { listFiles, createFile, deleteFile, ingestFile, renameFile } from '../api/client'
import type { FileEntry } from '../types'

const DND_MIME = 'application/x-slice-path'

async function handleMove(srcPath: string, destDir: string) {
  if (!srcPath || !destDir) return
  if (destDir === srcPath) return
  if (destDir.startsWith(srcPath + '/')) return // prevent dropping folder into its own descendant
  const srcParent = srcPath.split('/').slice(0, -1).join('/')
  if (srcParent === destDir) return // already there
  const base = srcPath.split('/').pop() || srcPath
  const newPath = `${destDir}/${base}`
  try {
    await renameFile(srcPath, newPath)
    window.dispatchEvent(new CustomEvent('slice:refresh-tree'))
  } catch (err) {
    console.error('Move failed:', err)
    alert(`Move failed: ${err instanceof Error ? err.message : 'unknown error'}`)
  }
}

function dndProps(srcPath: string) {
  return {
    draggable: true,
    onDragStart: (e: React.DragEvent) => {
      e.dataTransfer.setData(DND_MIME, srcPath)
      e.dataTransfer.effectAllowed = 'move'
      e.stopPropagation()
    },
  }
}

function dropTargetProps(destDir: string, setDragOver: (b: boolean) => void) {
  return {
    onDragOver: (e: React.DragEvent) => {
      if (!e.dataTransfer.types.includes(DND_MIME)) return
      e.preventDefault()
      e.stopPropagation()
      e.dataTransfer.dropEffect = 'move'
      setDragOver(true)
    },
    onDragLeave: (e: React.DragEvent) => {
      if (e.currentTarget.contains(e.relatedTarget as Node)) return
      setDragOver(false)
    },
    onDrop: (e: React.DragEvent) => {
      if (!e.dataTransfer.types.includes(DND_MIME)) return
      e.preventDefault()
      e.stopPropagation()
      setDragOver(false)
      const srcPath = e.dataTransfer.getData(DND_MIME)
      void handleMove(srcPath, destDir)
    },
  }
}

async function createUntitledIn(dirPath: string, onSelect: (p: string) => void, known?: FileEntry[]) {
  try {
    const existing = known ?? (await listFiles(dirPath))
    const taken = new Set(existing.map(e => e.name))
    let name = 'untitled.md'
    let i = 2
    while (taken.has(name)) {
      name = `untitled ${i}.md`
      i++
    }
    const path = `${dirPath}/${name}`
    await createFile(path, '')
    onSelect(path)
    window.dispatchEvent(new CustomEvent('slice:refresh-tree'))
  } catch (err) {
    console.error('Failed to create untitled file:', err)
  }
}

interface FileTreeProps {
  rootPath: string
  label?: string
  onSelect: (path: string) => void
  selectedPath: string | null
  allowIngest?: boolean
  extraActions?: React.ReactNode
}

export function FileTree({ rootPath, label, onSelect, selectedPath, allowIngest, extraActions }: FileTreeProps) {
  const [entries, setEntries] = useState<FileEntry[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [expanded, setExpanded] = useState(true)
  const [showNewInput, setShowNewInput] = useState<'file' | 'folder' | null>(null)
  const [newName, setNewName] = useState('')
  const [hovered, setHovered] = useState(false)
  const [dragOver, setDragOver] = useState(false)
  const [ingesting, setIngesting] = useState(false)
  const ingestInputRef = useRef<HTMLInputElement>(null)

  const refresh = useCallback(() => {
    setLoading(true)
    listFiles(rootPath)
      .then(setEntries)
      .catch(err => setError(err.message))
      .finally(() => setLoading(false))
  }, [rootPath])

  useEffect(() => { refresh() }, [refresh])

  useEffect(() => {
    function onRefresh() { refresh() }
    window.addEventListener('slice:refresh-tree', onRefresh)
    return () => window.removeEventListener('slice:refresh-tree', onRefresh)
  }, [refresh])

  async function handleCreate() {
    if (!newName.trim()) return
    const path = `${rootPath}/${newName.trim()}`
    try {
      if (showNewInput === 'folder') {
        await createFile(`${path}/.gitkeep`, '')
      } else {
        await createFile(path.endsWith('.md') ? path : `${path}.md`, '')
      }
      setNewName('')
      setShowNewInput(null)
      refresh()
    } catch (err) {
      console.error('Failed to create:', err)
    }
  }

  async function handleDelete(path: string, name: string) {
    if (!confirm(`Delete "${name}"?`)) return
    try {
      await deleteFile(path)
      refresh()
    } catch (err) {
      console.error('Failed to delete:', err)
    }
  }

  async function handleIngest(files: FileList | null) {
    if (!files || files.length === 0) return
    setIngesting(true)
    try {
      for (const file of Array.from(files)) {
        await ingestFile(rootPath, file)
      }
      refresh()
    } catch (err) {
      console.error('Ingest failed:', err)
      alert(`Ingest failed: ${err instanceof Error ? err.message : 'unknown error'}`)
    } finally {
      setIngesting(false)
      if (ingestInputRef.current) ingestInputRef.current.value = ''
    }
  }

  return (
    <div style={{ marginBottom: 2 }}>
      <input
        ref={ingestInputRef}
        type="file"
        multiple
        style={{ display: 'none' }}
        onChange={e => handleIngest(e.target.files)}
        accept=".pdf,.docx,.pptx,.xlsx,.xls,.html,.htm,.csv,.json,.xml,.epub,.jpg,.jpeg,.png,.mp3,.wav"
      />
      {label && (
        <div
          {...dndProps(rootPath)}
          {...dropTargetProps(rootPath, setDragOver)}
          onMouseEnter={() => setHovered(true)}
          onMouseLeave={() => setHovered(false)}
          style={{
            padding: '6px 10px',
            fontSize: 13,
            display: 'flex',
            alignItems: 'center',
            gap: 6,
            fontWeight: 500,
            borderRadius: 8,
            cursor: 'pointer',
            color: dragOver ? '#4338ca' : '#334155',
            transition: 'all 0.15s ease',
            background: dragOver ? '#e0e7ff' : hovered ? '#f1f5f9' : 'transparent',
            outline: dragOver ? '2px dashed #6366f1' : 'none',
            outlineOffset: dragOver ? '-2px' : 0,
          }}
        >
          <span
            onClick={() => setExpanded(e => !e)}
            style={{
              fontSize: 9,
              width: 16,
              height: 16,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: '#94a3b8',
              flexShrink: 0,
              borderRadius: 4,
              transition: 'transform 0.15s ease',
              transform: expanded ? 'rotate(0deg)' : 'rotate(-90deg)',
            }}
          >
            <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
              <polyline points="6 9 12 15 18 9"/>
            </svg>
          </span>
          <span
            onClick={() => setExpanded(e => !e)}
            style={{
              flex: 1,
              minWidth: 0,
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              whiteSpace: 'nowrap',
            }}
          >
            {label}
          </span>
          {allowIngest && (
            <IconButton
              title={ingesting ? "Converting..." : "Import file"}
              onClick={(e) => { e.stopPropagation(); ingestInputRef.current?.click() }}
            >
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke={ingesting ? '#6366f1' : 'currentColor'} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/>
              </svg>
            </IconButton>
          )}
          {hovered && (
            <span style={{ display: 'flex', gap: 1, flexShrink: 0 }}>
              <IconButton
                title="New file"
                onClick={(e) => { e.stopPropagation(); setExpanded(true); void createUntitledIn(rootPath, onSelect, entries) }}
              >
                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="12" y1="18" x2="12" y2="12"/><line x1="9" y1="15" x2="15" y2="15"/>
                </svg>
              </IconButton>
              <IconButton
                title="New folder"
                onClick={(e) => { e.stopPropagation(); setShowNewInput('folder'); setExpanded(true) }}
              >
                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><line x1="12" y1="11" x2="12" y2="17"/><line x1="9" y1="14" x2="15" y2="14"/>
                </svg>
              </IconButton>
              {extraActions}
            </span>
          )}
        </div>
      )}
      {expanded && (
        <div style={{ paddingLeft: label ? 16 : 0 }}>
          {showNewInput && (
            <NewInputRow
              value={newName}
              onChange={setNewName}
              onSubmit={handleCreate}
              onCancel={() => { setShowNewInput(null); setNewName('') }}
              placeholder={showNewInput === 'folder' ? 'folder name' : 'filename.md'}
            />
          )}
          {loading && <div style={{ fontSize: 12, color: '#94a3b8', padding: '6px 10px', animation: 'pulse 1.5s infinite' }}>Loading...</div>}
          {error && <div style={{ fontSize: 12, color: '#ef4444', padding: '6px 10px' }}>{error}</div>}
          {!loading && !error && entries.length === 0 && !showNewInput && (
            <div style={{ fontSize: 12, color: '#cbd5e1', padding: '6px 10px', fontStyle: 'italic' }}>Empty</div>
          )}
          {entries.map(entry => (
            entry.is_dir ? (
              <DirectoryNode
                key={entry.path}
                entry={entry}
                onSelect={onSelect}
                selectedPath={selectedPath}
                onDelete={() => handleDelete(entry.path, entry.name)}
              />
            ) : (
              <FileNode
                key={entry.path}
                entry={entry}
                onSelect={onSelect}
                selected={selectedPath === entry.path}
                onDelete={() => handleDelete(entry.path, entry.name)}
              />
            )
          ))}
        </div>
      )}
    </div>
  )
}

function DirectoryNode({
  entry,
  onSelect,
  selectedPath,
  onDelete,
}: {
  entry: FileEntry
  onSelect: (path: string) => void
  selectedPath: string | null
  onDelete: () => void
}) {
  const [expanded, setExpanded] = useState(false)
  const [hovered, setHovered] = useState(false)
  const [dragOver, setDragOver] = useState(false)
  const [showNewInput, setShowNewInput] = useState<'file' | 'folder' | null>(null)
  const [newName, setNewName] = useState('')
  const [refreshKey, setRefreshKey] = useState(0)

  async function handleCreate() {
    if (!newName.trim()) return
    const path = `${entry.path}/${newName.trim()}`
    try {
      if (showNewInput === 'folder') {
        await createFile(`${path}/.gitkeep`, '')
      } else {
        await createFile(path.endsWith('.md') ? path : `${path}.md`, '')
      }
      setNewName('')
      setShowNewInput(null)
      setRefreshKey(k => k + 1)
    } catch (err) {
      console.error('Failed to create:', err)
    }
  }

  return (
    <div>
      <div
        {...dndProps(entry.path)}
        {...dropTargetProps(entry.path, setDragOver)}
        onMouseEnter={() => setHovered(true)}
        onMouseLeave={() => setHovered(false)}
        style={{
          padding: '4px 10px',
          cursor: 'pointer',
          fontSize: 13,
          display: 'flex',
          alignItems: 'center',
          gap: 6,
          borderRadius: 7,
          transition: 'all 0.12s ease',
          background: dragOver ? '#e0e7ff' : hovered ? '#f1f5f9' : 'transparent',
          outline: dragOver ? '2px dashed #6366f1' : 'none',
          outlineOffset: dragOver ? '-2px' : 0,
          color: dragOver ? '#4338ca' : '#334155',
        }}
      >
        <span
          onClick={() => setExpanded(e => !e)}
          style={{
            width: 16,
            height: 16,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: '#94a3b8',
            flexShrink: 0,
            transition: 'transform 0.15s ease',
            transform: expanded ? 'rotate(0deg)' : 'rotate(-90deg)',
          }}
        >
          <svg width="9" height="9" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="6 9 12 15 18 9"/>
          </svg>
        </span>
        <svg width="14" height="14" viewBox="0 0 24 24" fill={expanded ? '#fbbf24' : '#cbd5e1'} stroke="none" style={{ flexShrink: 0, transition: 'fill 0.15s ease' }}>
          <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>
        </svg>
        <span
          onClick={() => setExpanded(e => !e)}
          style={{
            flex: 1,
            minWidth: 0,
            overflow: 'hidden',
            textOverflow: 'ellipsis',
            whiteSpace: 'nowrap',
          }}
        >
          {entry.name}
        </span>
        {hovered && (
          <span style={{ display: 'flex', gap: 1 }}>
            <IconButton
              title="New file"
              onClick={(e) => {
                e.stopPropagation()
                setExpanded(true)
                void createUntitledIn(entry.path, onSelect)
                setRefreshKey(k => k + 1)
              }}
            >
              <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
                <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
              </svg>
            </IconButton>
            <IconButton
              title="Delete"
              onClick={(e) => { e.stopPropagation(); onDelete() }}
              danger
            >
              <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
              </svg>
            </IconButton>
          </span>
        )}
      </div>
      {expanded && (
        <div style={{ paddingLeft: 16 }}>
          {showNewInput && (
            <NewInputRow
              value={newName}
              onChange={setNewName}
              onSubmit={handleCreate}
              onCancel={() => { setShowNewInput(null); setNewName('') }}
              placeholder={showNewInput === 'folder' ? 'folder name' : 'filename.md'}
            />
          )}
          <FileTree
            key={refreshKey}
            rootPath={entry.path}
            onSelect={onSelect}
            selectedPath={selectedPath}
          />
        </div>
      )}
    </div>
  )
}

function FileNode({
  entry,
  onSelect,
  selected,
  onDelete,
}: {
  entry: FileEntry
  onSelect: (path: string) => void
  selected: boolean
  onDelete: () => void
}) {
  const [hovered, setHovered] = useState(false)

  return (
    <div
      {...dndProps(entry.path)}
      onClick={() => onSelect(entry.path)}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        padding: '5px 10px 5px 24px',
        cursor: 'pointer',
        fontSize: 13,
        display: 'flex',
        alignItems: 'center',
        gap: 7,
        borderRadius: 7,
        transition: 'all 0.12s ease',
        background: selected ? '#eef2ff' : hovered ? '#f8fafc' : 'transparent',
        color: selected ? '#4f46e5' : '#475569',
        fontWeight: selected ? 500 : 400,
      }}
    >
      <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke={selected ? '#6366f1' : '#94a3b8'} strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{ flexShrink: 0, transition: 'stroke 0.12s' }}>
        <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/>
      </svg>
      <span style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
        {entry.name}
      </span>
      {hovered && (
        <IconButton
          title="Delete"
          onClick={(e) => { e.stopPropagation(); onDelete() }}
          danger
        >
          <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
          </svg>
        </IconButton>
      )}
    </div>
  )
}

function IconButton({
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
  const [hovered, setHovered] = useState(false)
  return (
    <span
      onClick={onClick}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        position: 'relative',
        display: 'inline-flex',
        alignItems: 'center',
        justifyContent: 'center',
        width: 22,
        height: 22,
        borderRadius: 5,
        cursor: 'pointer',
        color: danger ? (hovered ? '#ef4444' : '#94a3b8') : (hovered ? '#6366f1' : '#94a3b8'),
        background: hovered ? (danger ? '#fef2f2' : '#eef2ff') : 'transparent',
        transition: 'all 0.15s ease',
      }}
    >
      {children}
      {hovered && <Tooltip label={title} />}
    </span>
  )
}

export function Tooltip({ label }: { label: string }) {
  return (
    <span
      style={{
        position: 'absolute',
        bottom: 'calc(100% + 6px)',
        left: '50%',
        transform: 'translateX(-50%)',
        padding: '4px 8px',
        fontSize: 11,
        fontWeight: 500,
        color: '#fff',
        background: '#1e293b',
        borderRadius: 5,
        whiteSpace: 'nowrap',
        boxShadow: '0 4px 12px rgba(15, 23, 42, 0.18)',
        pointerEvents: 'none',
        zIndex: 20,
        animation: 'fadeIn 0.1s ease',
      }}
    >
      {label}
    </span>
  )
}

function NewInputRow({
  value,
  onChange,
  onSubmit,
  onCancel,
  placeholder,
}: {
  value: string
  onChange: (v: string) => void
  onSubmit: () => void
  onCancel: () => void
  placeholder: string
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
    <div ref={ref} style={{ display: 'flex', gap: 4, padding: '3px 10px', alignItems: 'center' }}>
      <input
        autoFocus
        value={value}
        onChange={e => onChange(e.target.value)}
        onKeyDown={e => {
          if (e.key === 'Enter') onSubmit()
          if (e.key === 'Escape') onCancel()
        }}
        placeholder={placeholder}
        style={{
          flex: 1,
          fontSize: 12,
          padding: '5px 10px',
          border: '1px solid #c7d2fe',
          borderRadius: 7,
          outline: 'none',
          background: '#fff',
          boxShadow: '0 0 0 3px rgba(99,102,241,0.08)',
          color: '#1e293b',
        }}
      />
      <IconButton title="Cancel" onClick={onCancel}>
        <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
          <line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/>
        </svg>
      </IconButton>
    </div>
  )
}
