import { apiFetch, getAccessToken } from '../api/client'

export interface Thread {
  id: string
  user_id: string
  title: string
  created_at: number
  updated_at: number
}

export interface ToolCall {
  id: string
  name: string
  args: Record<string, unknown>
}

export interface StoredMessage {
  id: string
  thread_id: string
  role: 'system' | 'user' | 'assistant' | 'tool'
  content: string
  tool_calls?: ToolCall[]
  tool_call_id?: string
  created_at: number
}

export interface ToolResult {
  call_id: string
  output: string
  is_error: boolean
}

export type StreamEvent =
  | { type: 'text_delta'; delta: string }
  | { type: 'tool_call'; id: string; name: string; args: Record<string, unknown> }
  | { type: 'tool_result'; call_id: string; output: string; is_error: boolean }
  | { type: 'end' }
  | { type: 'error'; error: string }

export interface LLMSettings {
  provider: string
  model: string
  base_url: string
  has_api_key: boolean
  configured: boolean
}

export async function listThreads(): Promise<Thread[]> {
  const res = await apiFetch('/api/chat/threads')
  if (!res.ok) throw new Error(`threads list failed: ${res.status}`)
  return res.json()
}

export async function createThread(): Promise<Thread> {
  const res = await apiFetch('/api/chat/threads', { method: 'POST' })
  if (!res.ok) throw new Error(`thread create failed: ${res.status}`)
  return res.json()
}

export async function renameThread(id: string, title: string): Promise<void> {
  const res = await apiFetch(`/api/chat/threads/${id}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title }),
  })
  if (!res.ok) throw new Error(`rename failed: ${res.status}`)
}

export async function deleteThread(id: string): Promise<void> {
  const res = await apiFetch(`/api/chat/threads/${id}`, { method: 'DELETE' })
  if (!res.ok) throw new Error(`delete failed: ${res.status}`)
}

export async function listMessages(id: string): Promise<StoredMessage[]> {
  const res = await apiFetch(`/api/chat/threads/${id}/messages`)
  if (!res.ok) throw new Error(`messages failed: ${res.status}`)
  return res.json()
}

export async function getLLMSettings(): Promise<LLMSettings> {
  const res = await apiFetch('/api/settings/llm')
  if (!res.ok) throw new Error(`settings failed: ${res.status}`)
  return res.json()
}

export async function putLLMSettings(settings: {
  provider: string
  model: string
  base_url?: string
  api_key?: string
}): Promise<void> {
  const res = await apiFetch('/api/settings/llm', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(settings),
  })
  if (!res.ok) {
    const txt = await res.text()
    throw new Error(`settings save failed: ${res.status} ${txt}`)
  }
}

// sendMessage POSTs to the SSE endpoint and invokes onEvent for every frame.
// Returns a promise that resolves when the stream ends.
export async function sendMessage(
  threadId: string,
  content: string,
  onEvent: (ev: StreamEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  const token = getAccessToken()
  const res = await fetch(`/api/chat/threads/${threadId}/messages`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify({ content }),
    signal,
  })
  if (!res.ok || !res.body) {
    const txt = await res.text().catch(() => '')
    throw new Error(`send failed: ${res.status} ${txt}`)
  }
  const reader = res.body.getReader()
  const decoder = new TextDecoder()
  let buf = ''
  while (true) {
    const { value, done } = await reader.read()
    if (done) break
    buf += decoder.decode(value, { stream: true })
    let idx: number
    while ((idx = buf.indexOf('\n\n')) !== -1) {
      const frame = buf.slice(0, idx)
      buf = buf.slice(idx + 2)
      const ev = parseFrame(frame)
      if (ev) onEvent(ev)
    }
  }
}

function parseFrame(frame: string): StreamEvent | null {
  let event = ''
  let data = ''
  for (const line of frame.split('\n')) {
    if (line.startsWith('event:')) event = line.slice(6).trim()
    else if (line.startsWith('data:')) data += line.slice(5).trim()
  }
  if (!event) return null
  let payload: Record<string, unknown> = {}
  try {
    payload = data ? JSON.parse(data) : {}
  } catch {
    return null
  }
  switch (event) {
    case 'text_delta':
      return { type: 'text_delta', delta: String(payload.delta ?? '') }
    case 'tool_call':
      return {
        type: 'tool_call',
        id: String(payload.id ?? ''),
        name: String(payload.name ?? ''),
        args: (payload.args as Record<string, unknown>) ?? {},
      }
    case 'tool_result':
      return {
        type: 'tool_result',
        call_id: String(payload.call_id ?? ''),
        output: String(payload.output ?? ''),
        is_error: Boolean(payload.is_error),
      }
    case 'end':
      return { type: 'end' }
    case 'error':
      return { type: 'error', error: String(payload.error ?? 'unknown error') }
    default:
      return null
  }
}
