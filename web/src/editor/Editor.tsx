import { useEffect, useRef, useCallback, useState } from 'react'
import { useEditor, EditorContent } from '@tiptap/react'
import Collaboration from '@tiptap/extension-collaboration'
import CollaborationCursor from '@tiptap/extension-collaboration-cursor'
import { createExtensions } from './extensions'
import { createCollabSession, generateClientId, randomColor } from './collaboration'
import { markdownToHtml, htmlToMarkdown } from './markdown'
import type { CollabSession } from './collaboration'

interface EditorProps {
  filePath: string
  initialContent: string
  etag: string
  userName: string
  onSave: (content: string, etag: string) => Promise<string>
}

export function Editor({ filePath, initialContent, etag, userName, onSave }: EditorProps) {
  const sessionRef = useRef<CollabSession | null>(null)
  const etagRef = useRef(etag)
  const saveTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const clientId = useRef(generateClientId())
  const color = useRef(randomColor())
  const [saving, setSaving] = useState(false)
  const [lastSaved, setLastSaved] = useState<string | null>(null)

  useEffect(() => {
    etagRef.current = etag
  }, [etag])

  useEffect(() => {
    const session = createCollabSession(filePath, clientId.current, {
      name: userName,
      color: color.current,
    })
    sessionRef.current = session
    return () => {
      session.destroy()
      sessionRef.current = null
    }
  }, [filePath, userName])

  const session = sessionRef.current

  const editor = useEditor({
    extensions: [
      ...createExtensions(),
      ...(session ? [
        Collaboration.configure({ document: session.ydoc }),
        CollaborationCursor.configure({
          provider: session.provider,
          user: { name: userName, color: color.current },
        }),
      ] : []),
    ],
    content: markdownToHtml(initialContent),
  }, [session])

  // When Collaboration is active, TipTap ignores `content` and uses the Yjs doc.
  // If the Yjs doc is empty (first load), inject the file content.
  useEffect(() => {
    if (editor && session && initialContent) {
      const ydocContent = session.ydoc.getXmlFragment('default').toString()
      if (!ydocContent || ydocContent === '<undefined></undefined>') {
        editor.commands.setContent(markdownToHtml(initialContent))
      }
    }
  }, [editor, session, initialContent])

  const handleSave = useCallback(async () => {
    if (!editor) return
    setSaving(true)
    const html = editor.getHTML()
    const md = htmlToMarkdown(html)
    try {
      const newEtag = await onSave(md, etagRef.current)
      etagRef.current = newEtag
      setLastSaved(new Date().toLocaleTimeString())
    } catch (err) {
      console.error('Save failed:', err)
    } finally {
      setSaving(false)
    }
  }, [editor, onSave])

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 's') {
        e.preventDefault()
        handleSave()
      }
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [handleSave])

  // Auto-save on content changes with 2-second debounce
  useEffect(() => {
    if (!editor) return
    const handler = () => {
      if (saveTimerRef.current) clearTimeout(saveTimerRef.current)
      saveTimerRef.current = setTimeout(() => {
        handleSave()
      }, 2000)
    }
    editor.on('update', handler)
    return () => {
      editor.off('update', handler)
      if (saveTimerRef.current) clearTimeout(saveTimerRef.current)
    }
  }, [editor, handleSave])

  const fileName = filePath.split('/').pop() || filePath
  const breadcrumbs = filePath.split('/').slice(0, -1)

  return (
    <div style={{
      maxWidth: 780,
      margin: '0 auto',
      paddingTop: 12,
      animation: 'fadeIn 0.3s ease',
    }}>
      {/* Header */}
      <div style={{
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'flex-start',
        marginBottom: 24,
        paddingBottom: 16,
        borderBottom: '1px solid #f1f5f9',
      }}>
        <div style={{ minWidth: 0 }}>
          <div style={{
            fontSize: 18,
            fontWeight: 600,
            color: '#0f172a',
            letterSpacing: '-0.02em',
            lineHeight: 1.3,
          }}>{fileName}</div>
          <div style={{
            fontSize: 12,
            color: '#94a3b8',
            marginTop: 4,
            display: 'flex',
            alignItems: 'center',
            gap: 4,
            flexWrap: 'wrap',
          }}>
            {breadcrumbs.map((part, i) => (
              <span key={i} style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                <span>{part}</span>
                {i < breadcrumbs.length - 1 && (
                  <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="#cbd5e1" strokeWidth="2" strokeLinecap="round">
                    <polyline points="9 18 15 12 9 6"/>
                  </svg>
                )}
              </span>
            ))}
          </div>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, flexShrink: 0 }}>
          {lastSaved && (
            <span style={{
              fontSize: 11,
              color: '#94a3b8',
              display: 'flex',
              alignItems: 'center',
              gap: 4,
            }}>
              <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="#a5b4fc" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="20 6 9 17 4 12"/>
              </svg>
              {lastSaved}
            </span>
          )}
          <button
            onClick={handleSave}
            disabled={saving}
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: 6,
              padding: '7px 16px',
              fontSize: 13,
              fontWeight: 500,
              border: 'none',
              borderRadius: 9,
              background: saving
                ? '#e0e7ff'
                : 'linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)',
              color: saving ? '#6366f1' : '#fff',
              cursor: saving ? 'default' : 'pointer',
              transition: 'all 0.2s ease',
              boxShadow: saving ? 'none' : '0 2px 8px rgba(99, 102, 241, 0.25)',
            }}
          >
            {saving ? (
              <>
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" style={{ animation: 'spin 1s linear infinite' }}>
                  <path d="M21 12a9 9 0 1 1-6.219-8.56"/>
                </svg>
                Saving
              </>
            ) : (
              <>
                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/>
                  <polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/>
                </svg>
                Save
              </>
            )}
          </button>
        </div>
      </div>

      {/* Editor */}
      <EditorContent
        editor={editor}
        style={{
          minHeight: 500,
          fontSize: 15,
          lineHeight: 1.75,
          color: '#1e293b',
        }}
      />
    </div>
  )
}
