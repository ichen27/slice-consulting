import { useState } from 'react'

export function App() {
  const [currentFile, _setCurrentFile] = useState<string | null>(null)
  void _setCurrentFile

  return (
    <div style={{ display: 'flex', height: '100vh' }}>
      <aside style={{ width: 260, borderRight: '1px solid #e0e0e0', padding: 16, overflowY: 'auto' }}>
        <h2 style={{ fontSize: 16, marginBottom: 16 }}>Slice Consulting</h2>
        <p style={{ color: '#888', fontSize: 13 }}>Sidebar coming soon</p>
      </aside>
      <main style={{ flex: 1, padding: 24 }}>
        {currentFile ? (
          <p>Editing: {currentFile}</p>
        ) : (
          <p style={{ color: '#888' }}>Select a file to start editing</p>
        )}
      </main>
    </div>
  )
}
