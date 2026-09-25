// DeepView is the notes browser + editor scoped to a single space.
// Reached via /w/:spaceId/notes.

import { useState, useCallback, useEffect } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useAuth } from '../auth/AuthProvider'
import { Sidebar } from '../sidebar/Sidebar'
import { Editor } from '../editor/Editor'
import { GraphView } from '../graph/GraphView'
import { readFile, writeFile } from '../api/client'
import { getSpace, type SpaceDetail } from './api'

export function DeepView() {
  const { user } = useAuth()
  const { spaceId = '' } = useParams()
  const [detail, setDetail] = useState<SpaceDetail | null>(null)
  const [currentFile, setCurrentFile] = useState<string | null>(null)
  const [fileContent, setFileContent] = useState<string>('')
  const [fileEtag, setFileEtag] = useState<string>('')
  const [showGraph, setShowGraph] = useState(false)

  useEffect(() => {
    if (!spaceId) return
    getSpace(spaceId).then(setDetail).catch(() => {})
  }, [spaceId])

  const rootPath = spaceId ? `spaces/${spaceId}/notes` : ''
  const title = detail?.space.Name || 'Notes'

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
      <Sidebar onSelectFile={handleSelectFile} selectedFile={currentFile} rootPath={rootPath} title={title} />
      <main style={{ flex: 1, display: 'flex', flexDirection: 'column', overflowY: 'auto' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '14px 28px 0' }}>
          <Link to="/" style={{ fontSize: 13, color: '#177B70', textDecoration: 'none' }}>← Dashboard</Link>
          <button
            onClick={() => setShowGraph(g => !g)}
            style={{
              padding: '7px 16px', fontSize: 13, fontWeight: 500,
              border: showGraph ? 'none' : '1px solid #e2e8f0', borderRadius: 9,
              background: showGraph ? 'linear-gradient(135deg, #177B70 0%, #12655D 100%)' : '#fff',
              color: showGraph ? '#fff' : '#475569', cursor: 'pointer',
            }}
          >
            {showGraph ? 'Editor' : 'Graph'}
          </button>
        </div>
        <div style={{ flex: 1, padding: '0 28px 28px' }}>
          {showGraph ? (
            <GraphView scope={rootPath} onSelectFile={handleSelectFile} />
          ) : currentFile ? (
            <Editor key={currentFile} filePath={currentFile} initialContent={fileContent} etag={fileEtag} userName={user.name} onSave={handleSave} />
          ) : (
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', color: '#94a3b8', fontSize: 14 }}>
              Open a note from the sidebar, or search this workspace to find a source.
            </div>
          )}
        </div>
      </main>
    </div>
  )
}
