import { useState, useCallback } from 'react'
import { AuthProvider, useAuth } from './auth/AuthProvider'
import { LoginPage } from './auth/LoginPage'
import { Sidebar } from './sidebar/Sidebar'
import { Editor } from './editor/Editor'
import { readFile, writeFile } from './api/client'

function AppInner() {
  const { user, loading } = useAuth()
  const [currentFile, setCurrentFile] = useState<string | null>(null)
  const [fileContent, setFileContent] = useState<string>('')
  const [fileEtag, setFileEtag] = useState<string>('')

  const handleSelectFile = useCallback(async (path: string) => {
    try {
      const { content, etag } = await readFile(path)
      setCurrentFile(path)
      setFileContent(content)
      setFileEtag(etag)
    } catch (err) {
      console.error('Failed to open file:', err)
    }
  }, [])

  const handleSave = useCallback(async (content: string, etag: string): Promise<string> => {
    if (!currentFile) throw new Error('No file selected')
    const newEtag = await writeFile(currentFile, content, etag)
    setFileEtag(newEtag)
    return newEtag
  }, [currentFile])

  if (loading) {
    return <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100vh' }}>Loading...</div>
  }

  if (!user) {
    return <LoginPage />
  }

  return (
    <div style={{ display: 'flex', height: '100vh' }}>
      <Sidebar onSelectFile={handleSelectFile} selectedFile={currentFile} />
      <main style={{ flex: 1, padding: 24, overflowY: 'auto' }}>
        {currentFile ? (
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
            alignItems: 'center',
            justifyContent: 'center',
            height: '100%',
            color: '#888',
          }}>
            Select a file to start editing
          </div>
        )}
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
