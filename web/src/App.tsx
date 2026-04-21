import { useState, useCallback, useEffect } from 'react'
import { AuthProvider, useAuth } from './auth/AuthProvider'
import { LoginPage } from './auth/LoginPage'
import { Sidebar } from './sidebar/Sidebar'
import { Editor } from './editor/Editor'
import { GraphView } from './graph/GraphView'
import { readFile, writeFile } from './api/client'

function AppInner() {
  const { user, loading } = useAuth()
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
    } catch (err) {
      console.error('Failed to open file:', err)
    }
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

  if (loading) {
    return (
      <div style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        height: '100vh',
        background: '#ffffff',
      }}>
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 16 }}>
          <div style={{
            width: 36,
            height: 36,
            borderRadius: 10,
            background: 'linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            animation: 'pulse 2s infinite',
          }}>
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#fff" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
              <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/>
              <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/>
            </svg>
          </div>
          <span style={{ fontSize: 13, color: '#94a3b8', fontWeight: 500 }}>Loading...</span>
        </div>
      </div>
    )
  }

  if (!user) {
    return <LoginPage />
  }

  return (
    <div style={{ display: 'flex', height: '100vh', background: '#ffffff' }}>
      <Sidebar onSelectFile={handleSelectFile} selectedFile={currentFile} />
      <main style={{ flex: 1, display: 'flex', flexDirection: 'column', overflowY: 'auto' }}>
        {/* Top bar */}
        <div style={{
          display: 'flex',
          justifyContent: 'flex-end',
          alignItems: 'center',
          padding: '14px 28px 0',
          zIndex: 10,
          position: 'relative',
        }}>
          <button
            onClick={() => setShowGraph(g => !g)}
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: 7,
              padding: '7px 16px',
              fontSize: 13,
              fontWeight: 500,
              border: showGraph ? 'none' : '1px solid #e2e8f0',
              borderRadius: 9,
              background: showGraph ? 'linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)' : '#fff',
              color: showGraph ? '#fff' : '#475569',
              cursor: 'pointer',
              transition: 'all 0.2s ease',
              boxShadow: showGraph
                ? '0 2px 8px rgba(99, 102, 241, 0.3)'
                : '0 1px 2px rgba(0, 0, 0, 0.04)',
            }}
          >
            {showGraph ? (
              <>
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/>
                </svg>
                Editor
              </>
            ) : (
              <>
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="18" r="3"/>
                  <line x1="6" y1="9" x2="6" y2="15"/><path d="M6 6h12v12"/>
                </svg>
                Graph
              </>
            )}
          </button>
        </div>

        {/* Content */}
        <div style={{ flex: 1, padding: '0 28px 28px' }}>
          {showGraph ? (
            <GraphView
              scope={user ? `users/${user.id}` : ''}
              onSelectFile={handleSelectFile}
            />
          ) : currentFile ? (
            <Editor
              key={currentFile}
              filePath={currentFile}
              initialContent={fileContent}
              etag={fileEtag}
              userName={user.name}
              onSave={handleSave}
            />
          ) : (
            <div style={{
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              height: '100%',
              gap: 16,
              animation: 'fadeIn 0.4s ease',
            }}>
              <div style={{
                width: 64,
                height: 64,
                borderRadius: 16,
                background: 'linear-gradient(135deg, #f1f5f9 0%, #e2e8f0 100%)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
              }}>
                <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="#94a3b8" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
                  <polyline points="14 2 14 8 20 8"/>
                  <line x1="16" y1="13" x2="8" y2="13"/>
                  <line x1="16" y1="17" x2="8" y2="17"/>
                  <polyline points="10 9 9 9 8 9"/>
                </svg>
              </div>
              <div style={{ textAlign: 'center' }}>
                <div style={{ fontSize: 15, fontWeight: 500, color: '#475569', marginBottom: 4 }}>
                  Select a file to start editing
                </div>
                <div style={{ fontSize: 13, color: '#94a3b8' }}>
                  Choose from the sidebar or create a new one
                </div>
              </div>
            </div>
          )}
        </div>
      </main>
    </div>
  )
}

export function App() {
  return (
    <AuthProvider>
      <AppInner />
    </AuthProvider>
  )
}
