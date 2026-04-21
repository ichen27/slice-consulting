import { useEffect, useMemo, useRef, useState } from 'react'
import { listMessages, sendMessage, type StoredMessage, type ToolResult } from './api'
import { ToolCallCard } from './ToolCallCard'

type LiveBubble =
  | { kind: 'text'; role: 'user' | 'assistant'; content: string }
  | { kind: 'tool'; callId: string; name: string; args: Record<string, unknown>; result?: ToolResult; pending: boolean }
  | { kind: 'error'; message: string }

interface Props {
  threadId: string
  onThreadUpdated?: () => void
}

export function ChatView({ threadId, onThreadUpdated }: Props) {
  const [history, setHistory] = useState<StoredMessage[]>([])
  const [live, setLive] = useState<LiveBubble[]>([])
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const scrollerRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    setLive([])
    listMessages(threadId).then(setHistory).catch(() => setHistory([]))
  }, [threadId])

  useEffect(() => {
    const el = scrollerRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [history, live])

  const bubbles = useMemo<LiveBubble[]>(() => {
    const out: LiveBubble[] = []
    for (const m of history) {
      if (m.role === 'user') out.push({ kind: 'text', role: 'user', content: m.content })
      else if (m.role === 'assistant') {
        if (m.content) out.push({ kind: 'text', role: 'assistant', content: m.content })
        for (const tc of m.tool_calls ?? []) {
          out.push({ kind: 'tool', callId: tc.id, name: tc.name, args: tc.args, pending: false })
        }
      } else if (m.role === 'tool') {
        // attach result to last matching tool card
        const lastIdx = [...out].reverse().findIndex((b) => b.kind === 'tool' && b.callId === m.tool_call_id)
        if (lastIdx >= 0) {
          const realIdx = out.length - 1 - lastIdx
          const existing = out[realIdx] as Extract<LiveBubble, { kind: 'tool' }>
          out[realIdx] = { ...existing, result: { call_id: m.tool_call_id ?? '', output: m.content, is_error: false }, pending: false }
        }
      }
    }
    return out.concat(live)
  }, [history, live])

  async function onSubmit() {
    if (!input.trim() || sending) return
    const userText = input
    setInput('')
    setSending(true)

    // optimistic user bubble
    setLive([{ kind: 'text', role: 'user', content: userText }, { kind: 'text', role: 'assistant', content: '' }])
    let asstIndex = 1

    try {
      await sendMessage(threadId, userText, (ev) => {
        setLive((prev) => {
          const next = [...prev]
          switch (ev.type) {
            case 'text_delta': {
              const a = next[asstIndex]
              if (a && a.kind === 'text' && a.role === 'assistant') {
                next[asstIndex] = { ...a, content: a.content + ev.delta }
              }
              return next
            }
            case 'tool_call': {
              next.push({ kind: 'tool', callId: ev.id, name: ev.name, args: ev.args, pending: true })
              // after a tool call, provider will send a new assistant message; prime a fresh empty bubble
              next.push({ kind: 'text', role: 'assistant', content: '' })
              asstIndex = next.length - 1
              return next
            }
            case 'tool_result': {
              for (let i = next.length - 1; i >= 0; i--) {
                const b = next[i]
                if (b.kind === 'tool' && b.callId === ev.call_id) {
                  next[i] = { ...b, pending: false, result: { call_id: ev.call_id, output: ev.output, is_error: ev.is_error } }
                  break
                }
              }
              return next
            }
            case 'error': {
              next.push({ kind: 'error', message: ev.error })
              return next
            }
            default:
              return next
          }
        })
      })
    } catch (e) {
      setLive((prev) => [...prev, { kind: 'error', message: (e as Error).message }])
    }

    // reload persisted history and clear live
    try {
      const fresh = await listMessages(threadId)
      setHistory(fresh)
      setLive([])
      onThreadUpdated?.()
    } catch {}
    setSending(false)
  }

  return (
    <div className="chat-view">
      <div className="chat-view__messages" ref={scrollerRef}>
        {bubbles.length === 0 && <div className="chat-view__empty">Say hi to start chatting.</div>}
        {bubbles.map((b, i) => {
          if (b.kind === 'text') {
            if (!b.content && sending && b.role === 'assistant') return null
            return (
              <div key={i} className={`msg msg--${b.role}`}>
                <div className="msg__bubble">{b.content}</div>
              </div>
            )
          }
          if (b.kind === 'tool') {
            return <ToolCallCard key={i} name={b.name} args={b.args} result={b.result} pending={b.pending} />
          }
          return (
            <div key={i} className="chat-error">{b.message}</div>
          )
        })}
      </div>
      <div className="chat-view__composer">
        <textarea
          className="chat-view__textarea"
          placeholder="Ask the assistant… (it can read and write files in your vault)"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
              e.preventDefault()
              onSubmit()
            }
          }}
          disabled={sending}
          rows={2}
        />
        <button className="chat-view__send" onClick={onSubmit} disabled={sending || !input.trim()}>
          {sending ? '…' : 'Send'}
        </button>
      </div>
    </div>
  )
}
