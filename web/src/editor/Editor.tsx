import { useEffect, useRef, useCallback } from 'react'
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
  const saveTimerRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const clientId = useRef(generateClientId())
  const color = useRef(randomColor())

  // Update etag ref when prop changes
  useEffect(() => {
    etagRef.current = etag
  }, [etag])

  // Create collaboration session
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

  const handleSave = useCallback(async () => {
    if (!editor) return
    const html = editor.getHTML()
    const md = htmlToMarkdown(html)
    try {
      const newEtag = await onSave(md, etagRef.current)
      etagRef.current = newEtag
    } catch (err) {
      console.error('Save failed:', err)
    }
  }, [editor, onSave])

  // Ctrl+S manual save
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

  // 30-second auto-save (designated saver)
  useEffect(() => {
    saveTimerRef.current = setInterval(() => {
      handleSave()
    }, 30_000)
    return () => {
      if (saveTimerRef.current) {
        clearInterval(saveTimerRef.current)
      }
    }
  }, [handleSave])

  return (
    <div style={{ maxWidth: 800, margin: '0 auto' }}>
      <div style={{
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        marginBottom: 12,
        paddingBottom: 8,
        borderBottom: '1px solid #e0e0e0',
      }}>
        <span style={{ fontSize: 14, color: '#666' }}>{filePath}</span>
        <button
          onClick={handleSave}
          style={{
            padding: '4px 12px',
            fontSize: 13,
            border: '1px solid #ccc',
            borderRadius: 4,
            background: '#fff',
            cursor: 'pointer',
          }}
        >
          Save
        </button>
      </div>
      <EditorContent
        editor={editor}
        style={{
          minHeight: 400,
          fontSize: 15,
          lineHeight: 1.6,
        }}
      />
    </div>
  )
}
