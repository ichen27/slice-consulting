import { useState, useEffect, useCallback } from 'react'
import { listFiles } from '../api/client'
import type { FileEntry } from '../types'

interface FileTreeProps {
  rootPath: string
  label?: string
  onSelect: (path: string) => void
  selectedPath: string | null
}

export function FileTree({ rootPath, label, onSelect, selectedPath }: FileTreeProps) {
  const [entries, setEntries] = useState<FileEntry[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [expanded, setExpanded] = useState(true)

  useEffect(() => {
    setLoading(true)
    listFiles(rootPath)
      .then(setEntries)
      .catch(err => setError(err.message))
      .finally(() => setLoading(false))
  }, [rootPath])

  return (
    <div style={{ marginBottom: 4 }}>
      {label && (
        <div
          onClick={() => setExpanded(e => !e)}
          style={{
            padding: '3px 0',
            cursor: 'pointer',
            fontSize: 13,
            display: 'flex',
            alignItems: 'center',
            gap: 4,
            fontWeight: 500,
          }}
        >
          <span style={{ fontSize: 10, width: 12, textAlign: 'center' }}>
            {expanded ? '\u25BC' : '\u25B6'}
          </span>
          <span>{label}</span>
        </div>
      )}
      {expanded && (
        <div style={{ paddingLeft: label ? 12 : 0 }}>
          {loading && <div style={{ fontSize: 12, color: '#999', padding: '4px 0' }}>Loading...</div>}
          {error && <div style={{ fontSize: 12, color: '#c00', padding: '4px 0' }}>{error}</div>}
          {!loading && !error && entries.length === 0 && (
            <div style={{ fontSize: 12, color: '#999', padding: '4px 0' }}>Empty</div>
          )}
          {entries.map(entry => (
            entry.is_dir ? (
              <DirectoryNode
                key={entry.path}
                entry={entry}
                onSelect={onSelect}
                selectedPath={selectedPath}
              />
            ) : (
              <FileNode
                key={entry.path}
                entry={entry}
                onSelect={onSelect}
                selected={selectedPath === entry.path}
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
}: {
  entry: FileEntry
  onSelect: (path: string) => void
  selectedPath: string | null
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
}: {
  entry: FileEntry
  onSelect: (path: string) => void
  selected: boolean
}) {
  return (
    <div
      onClick={() => onSelect(entry.path)}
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
