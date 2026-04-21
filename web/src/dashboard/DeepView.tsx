// DeepView preserves the original sidebar + editor experience so users can
// still open/edit notes as before. Reached via /w/:spaceId/notes.
//
// NOTE: the existing Sidebar targets `users/<userId>` directly. Once the
// legacy→spaces migration runs, Sidebar will be updated to accept a
// space-scoped root path. Until then this view still points at the personal
// vault and is identical in behaviour to the pre-dashboard UI.

import { useState, useCallback, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../auth/AuthProvider'
import { Sidebar } from '../sidebar/Sidebar'
import { Editor } from '../editor/Editor'
import { GraphView } from '../graph/GraphView'
import { readFile, writeFile } from '../api/client'

export function DeepView() {
  const { user } = useAuth()
  const [currentFile, setCurrentFile] = useState<string | null>(null)
  const [fileContent, setFileContent] = useState<string>('')
  const [fileEtag, setFileEtag] = useState<string>('')
  const [showGraph, setShowGraph] = useState(false)

  const handleSelectFile = useCallback(async (path: string) => {
    try {
      const { content, etag } = await readFile(path)
      setCurrentFile(path)
      setFileContent(content)
      setFileEtag(etag)
      setShowGraph(false)
    } catch (err) { console.error('open:', err) }
  }, [])

  useEffect(() => {
    function onOpen(e: Event) {
      const path = (e as CustomEvent<{ path?: string }>).detail?.path
      if (path) handleSelectFile(path)
    }
    window.addEventListener('slice:open-file', onOpen)
    return () => window.removeEventListener('slice:open-file', onOpen)
  }, [handleSelectFile])

  const handleSave = useCallback(async (content: string, etag: string): Promise<string> => {
    if (!currentFile) throw new Error('No file selected')
    const newEtag = await writeFile(currentFile, content, etag)
    setFileEtag(newEtag)
    return newEtag
  }, [currentFile])

  if (!user) return null

  return (
    <div style={{ display: 'flex', height: '100vh', background: '#fff' }}>
      <Sidebar onSelectFile={handleSelectFile} selectedFile={currentFile} />
      <main style={{ flex: 1, display: 'flex', flexDirection: 'column', overflowY: 'auto' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '14px 28px 0' }}>
          <Link to="/" style={{ fontSize: 13, color: '#6366f1', textDecoration: 'none' }}>← Dashboard</Link>
          <button
            onClick={() => setShowGraph(g => !g)}
            style={{
              padding: '7px 16px', fontSize: 13, fontWeight: 500,
              border: showGraph ? 'none' : '1px solid #e2e8f0', borderRadius: 9,
              background: showGraph ? 'linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)' : '#fff',
              color: showGraph ? '#fff' : '#475569', cursor: 'pointer',
            }}
          >
            {showGraph ? 'Editor' : 'Graph'}
          </button>
        </div>
        <div style={{ flex: 1, padding: '0 28px 28px' }}>
          {showGraph ? (
            <GraphView scope={user ? `users/${user.id}` : ''} onSelectFile={handleSelectFile} />
          ) : currentFile ? (
            <Editor key={currentFile} filePath={currentFile} initialContent={fileContent} etag={fileEtag} userName={user.name} onSave={handleSave} />
          ) : (
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', color: '#94a3b8', fontSize: 14 }}>
              Select a file to start editing
            </div>
          )}
        </div>
      </main>
    </div>
  )
}
