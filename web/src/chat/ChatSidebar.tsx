import { useCallback, useEffect, useState } from 'react'
import { createThread, listThreads, type Thread } from './api'
import { ChatView } from './ChatView'
import { ThreadList, ThreadActions } from './ThreadList'
import { LLMSettingsPanel } from './LLMSettings'
import './chat.css'

export function ChatSidebar({ onClose }: { onClose?: () => void }) {
  const [threads, setThreads] = useState<Thread[]>([])
  const [activeId, setActiveId] = useState<string | null>(null)
  const [showSettings, setShowSettings] = useState(false)

  const refresh = useCallback(async () => {
    try {
      const list = await listThreads()
      setThreads(list)
      if (!activeId && list.length > 0) setActiveId(list[0].id)
      if (activeId && !list.find((t) => t.id === activeId)) {
        setActiveId(list[0]?.id ?? null)
      }
    } catch {}
  }, [activeId])

  useEffect(() => {
    refresh()
  }, [refresh])

  async function handleNew() {
    try {
      const t = await createThread()
      setThreads((prev) => [t, ...prev])
      setActiveId(t.id)
    } catch {}
  }

  const active = threads.find((t) => t.id === activeId) ?? null

  return (
    <aside className="chat-sidebar" aria-label="Chat assistant">
      <div className="chat-sidebar__header">
        <span className="chat-sidebar__title">Assistant</span>
        <ThreadList threads={threads} activeId={activeId} onSelect={setActiveId} onChanged={refresh} />
        <button className="chat-sidebar__btn" onClick={handleNew} title="New chat">+</button>
        <ThreadActions thread={active} onChanged={refresh} />
        <button
          className="chat-sidebar__btn"
          onClick={() => setShowSettings((v) => !v)}
          title="LLM settings"
        >
          ⚙
        </button>
        {onClose && (
          <button className="chat-sidebar__btn" onClick={onClose} title="Close">
            ×
          </button>
        )}
      </div>
      {showSettings && (
        <LLMSettingsPanel onClose={() => setShowSettings(false)} onSaved={refresh} />
      )}
      {activeId ? (
        <ChatView threadId={activeId} onThreadUpdated={refresh} />
      ) : (
        <div className="chat-view__empty" style={{ padding: 24 }}>
          <div style={{ marginBottom: 12 }}>No chat yet.</div>
          <button className="chat-view__send" onClick={handleNew}>Start a chat</button>
        </div>
      )}
    </aside>
  )
}
