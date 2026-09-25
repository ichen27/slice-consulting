import { useEffect, useRef, useCallback, useState } from 'react'
import { useEditor, EditorContent } from '@tiptap/react'
import Collaboration from '@tiptap/extension-collaboration'
import CollaborationCursor from '@tiptap/extension-collaboration-cursor'
import { createExtensions } from './extensions'
import { createCollabSession, generateClientId, randomColor } from './collaboration'
import { markdownToHtml, htmlToMarkdown } from './markdown'
import { writeFile } from '../api/client'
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
  const pendingRef = useRef(false)
  const savingRef = useRef(false)
  const clientId = useRef(generateClientId())
  const color = useRef(randomColor())
  const [saving, setSaving] = useState(false)
  const [lastSaved, setLastSaved] = useState<string | null>(null)
  const editorWrapRef = useRef<HTMLDivElement | null>(null)
  const [hoverLink, setHoverLink] = useState<{ target: string; resolved: string; top: number; left: number } | null>(null)

  const resolveWikilink = useCallback((target: string): string => {
    const t = target.endsWith('.md') ? target : target + '.md'
    const dir = filePath.split('/').slice(0, -1)
    const parts = [...dir, ...t.split('/')]
    const out: string[] = []
    for (const p of parts) {
      if (p === '..') out.pop()
      else if (p && p !== '.') out.push(p)
    }
    return out.join('/')
  }, [filePath])

  useEffect(() => {
    const wrap = editorWrapRef.current
    if (!wrap) return

    function onOver(e: MouseEvent) {
      const a = (e.target as HTMLElement | null)?.closest?.('a.wikilink, a[data-wikilink]') as HTMLAnchorElement | null
      if (!a || !wrap!.contains(a)) return
      const target = a.getAttribute('data-wikilink') || ''
      if (!target) return
      const r = a.getBoundingClientRect()
      const wr = wrap!.getBoundingClientRect()
      setHoverLink({
        target,
        resolved: resolveWikilink(target),
        top: r.top - wr.top - 8,
        left: r.left - wr.left,
      })
    }
    function onLeave(e: MouseEvent) {
      const to = e.relatedTarget as HTMLElement | null
      if (to && (to.closest?.('a.wikilink') || to.closest?.('.wikilink-popup'))) return
      setHoverLink(null)
    }
    function onClick(e: MouseEvent) {
      const a = (e.target as HTMLElement | null)?.closest?.('a.wikilink, a[data-wikilink]') as HTMLAnchorElement | null
      if (!a || !wrap!.contains(a)) return
      e.preventDefault()
      const target = a.getAttribute('data-wikilink') || ''
      if (!target) return
      window.dispatchEvent(new CustomEvent('slice:open-file', { detail: { path: resolveWikilink(target) } }))
    }

    wrap.addEventListener('mouseover', onOver)
    wrap.addEventListener('mouseout', onLeave)
    wrap.addEventListener('click', onClick)
    return () => {
      wrap.removeEventListener('mouseover', onOver)
      wrap.removeEventListener('mouseout', onLeave)
      wrap.removeEventListener('click', onClick)
    }
  }, [resolveWikilink])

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
      ...createExtensions(Boolean(session)),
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
    if (!editor || savingRef.current) return
    savingRef.current = true
    pendingRef.current = false
    setSaving(true)
    const md = htmlToMarkdown(editor.getHTML())
    try {
      const newEtag = await onSave(md, etagRef.current)
      etagRef.current = newEtag
      setLastSaved(new Date().toLocaleTimeString())
    } catch (err) {
      console.error('Save failed:', err)
      pendingRef.current = true
    } finally {
      savingRef.current = false
      setSaving(false)
      if (pendingRef.current) {
        if (saveTimerRef.current) clearTimeout(saveTimerRef.current)
        saveTimerRef.current = setTimeout(() => handleSave(), 2000)
      }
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

  // Auto-save on content changes with 1-second debounce
  useEffect(() => {
    if (!editor) return
    const handler = () => {
      pendingRef.current = true
      if (saveTimerRef.current) clearTimeout(saveTimerRef.current)
      saveTimerRef.current = setTimeout(() => handleSave(), 1000)
    }
    editor.on('update', handler)
    return () => {
      editor.off('update', handler)
      if (saveTimerRef.current) clearTimeout(saveTimerRef.current)
    }
  }, [editor, handleSave])

  // Flush pending edits on unmount (file switch, logout) using this Editor's
  // own filePath — bypass onSave to avoid writing to the new file after switch.
  useEffect(() => {
    return () => {
      if (!pendingRef.current || !editor) return
      const md = htmlToMarkdown(editor.getHTML())
      void writeFile(filePath, md, etagRef.current).catch(err => {
        console.error('Flush on unmount failed for', filePath, err)
      })
    }
  }, [editor, filePath])

  // Flush pending edits on tab close / refresh
  useEffect(() => {
    function onBeforeUnload() {
      if (!pendingRef.current || !editor) return
      const md = htmlToMarkdown(editor.getHTML())
      // sendBeacon is fire-and-forget; the server accepts PUT but beacon only
      // supports POST, so fall back to sync fetch with keepalive.
      try {
        fetch(`/api/files/${encodeURIComponent(filePath)}`, {
          method: 'PUT',
          headers: { 'Content-Type': 'text/plain', 'If-Match': etagRef.current },
          body: md,
          keepalive: true,
          credentials: 'include',
        })
      } catch {
        // best effort
      }
    }
    window.addEventListener('beforeunload', onBeforeUnload)
    return () => window.removeEventListener('beforeunload', onBeforeUnload)
  }, [editor, filePath])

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
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexShrink: 0, fontSize: 11, color: '#94a3b8' }}>
          {saving ? (
            <>
              <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="#177B70" strokeWidth="2.5" strokeLinecap="round" style={{ animation: 'spin 1s linear infinite' }}>
                <path d="M21 12a9 9 0 1 1-6.219-8.56"/>
              </svg>
              Saving…
            </>
          ) : lastSaved ? (
            <>
              <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="#a5b4fc" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="20 6 9 17 4 12"/>
              </svg>
              Saved {lastSaved}
            </>
          ) : null}
        </div>
      </div>

      {/* Editor */}
      <div ref={editorWrapRef} style={{ position: 'relative' }}>
        <style>{`
          a.wikilink {
            color: #10564F;
            text-decoration: none;
            background: rgba(176,90,15, 0.08);
            padding: 1px 4px;
            border-radius: 4px;
            border-bottom: 1px dashed rgba(176,90,15, 0.4);
            cursor: pointer;
            transition: background 0.15s ease, color 0.15s ease;
          }
          a.wikilink:hover {
            background: rgba(176,90,15, 0.16);
            color: #10564F;
          }
          .wikilink-popup {
            position: absolute;
            transform: translate(-4px, -100%);
            z-index: 50;
            display: inline-flex;
            align-items: center;
            gap: 8px;
            padding: 6px 10px;
            font-size: 12px;
            background: #1e293b;
            color: #fff;
            border-radius: 8px;
            box-shadow: 0 6px 18px rgba(15, 23, 42, 0.2);
            white-space: nowrap;
            animation: fadeIn 0.12s ease;
          }
          .wikilink-popup a {
            color: #8FCBBD;
            text-decoration: none;
            font-weight: 500;
            cursor: pointer;
          }
          .wikilink-popup a:hover { color: #fff; text-decoration: underline; }
          .wikilink-popup .path { color: #94a3b8; font-family: ui-monospace, monospace; font-size: 11px; }
        `}</style>
        <EditorContent
          editor={editor}
          style={{
            minHeight: 500,
            fontSize: 15,
            lineHeight: 1.75,
            color: '#1e293b',
          }}
        />
        {hoverLink && (
          <div
            className="wikilink-popup"
            style={{ top: hoverLink.top, left: hoverLink.left }}
            onMouseLeave={() => setHoverLink(null)}
          >
            <a
              onClick={() => {
                window.dispatchEvent(new CustomEvent('slice:open-file', { detail: { path: hoverLink.resolved } }))
                setHoverLink(null)
              }}
            >
              Open →
            </a>
            <span className="path">{hoverLink.resolved}</span>
          </div>
        )}
      </div>
    </div>
  )
}
