import { useState, useEffect, useCallback } from 'react'
import { listFiles } from '../api/client'
import type { FileEntry } from '../types'

interface FileTreeProps {
  root: string
  onSelectFile: (path: string) => void
  selectedFile: string | null
}

export function FileTree({ root, onSelectFile, selectedFile }: FileTreeProps) {
  const [entries, setEntries] = useState<FileEntry[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    setLoading(true)
    listFiles(root)
      .then(setEntries)
      .catch(err => setError(err.message))
      .finally(() => setLoading(false))
  }, [root])

  if (loading) return <div style={{ fontSize: 12, color: '#999', padding: '4px 0' }}>Loading...</div>
  if (error) return <div style={{ fontSize: 12, color: '#c00', padding: '4px 0' }}>{error}</div>
  if (entries.length === 0) return <div style={{ fontSize: 12, color: '#999', padding: '4px 0' }}>Empty</div>

  return (
    <div>
      {entries.map(entry => (
        entry.is_dir ? (
          <DirectoryNode
            key={entry.path}
            entry={entry}
            onSelectFile={onSelectFile}
            selectedFile={selectedFile}
          />
        ) : (
          <FileNode
            key={entry.path}
            entry={entry}
            onSelectFile={onSelectFile}
            selected={selectedFile === entry.path}
          />
        )
      ))}
    </div>
  )
}

function DirectoryNode({
  entry,
  onSelectFile,
  selectedFile,
}: {
  entry: FileEntry
  onSelectFile: (path: string) => void
  selectedFile: string | null
}) {
  const [expanded, setExpanded] = useState(false)

  const toggle = useCallback(() => setExpanded(e => !e), [])

  return (
    <div>
      <div
        onClick={toggle}
        style={{
          padding: '3px 0',
          cursor: 'pointer',
          fontSize: 13,
          display: 'flex',
          alignItems: 'center',
          gap: 4,
        }}
      >
        <span style={{ fontSize: 10, width: 12, textAlign: 'center' }}>
          {expanded ? '\u25BC' : '\u25B6'}
        </span>
        <span>{entry.name}</span>
      </div>
      {expanded && (
        <div style={{ paddingLeft: 16 }}>
          <FileTree
            root={entry.path}
            onSelectFile={onSelectFile}
            selectedFile={selectedFile}
          />
        </div>
      )}
    </div>
  )
}

function FileNode({
  entry,
  onSelectFile,
  selected,
}: {
  entry: FileEntry
  onSelectFile: (path: string) => void
  selected: boolean
}) {
  return (
    <div
      onClick={() => onSelectFile(entry.path)}
      style={{
        padding: '3px 0 3px 16px',
        cursor: 'pointer',
        fontSize: 13,
        background: selected ? '#e8f0fe' : 'transparent',
        borderRadius: 4,
      }}
    >
      {entry.name}
    </div>
  )
}
