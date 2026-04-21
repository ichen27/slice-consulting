import type { Thread } from './api'
import { renameThread, deleteThread } from './api'

interface Props {
  threads: Thread[]
  activeId: string | null
  onSelect: (id: string) => void
  onChanged: () => void
}

export function ThreadList({ threads, activeId, onSelect }: Props) {
  return (
    <select
      className="chat-sidebar__select"
      value={activeId ?? ''}
      onChange={(e) => onSelect(e.target.value)}
    >
      {threads.length === 0 && <option value="">No threads</option>}
      {threads.map((t) => (
        <option key={t.id} value={t.id}>
          {t.title}
        </option>
      ))}
    </select>
  )
}

export function ThreadActions({
  thread,
  onChanged,
}: {
  thread: Thread | null
  onChanged: () => void
}) {
  if (!thread) return null
  return (
    <>
      <button
        className="chat-sidebar__btn"
        title="Rename thread"
        onClick={async () => {
          const next = window.prompt('Rename thread:', thread.title)
          if (!next || next === thread.title) return
          await renameThread(thread.id, next)
          onChanged()
        }}
      >
        ✎
      </button>
      <button
        className="chat-sidebar__btn"
        title="Delete thread"
        onClick={async () => {
          if (!window.confirm('Delete this chat thread?')) return
          await deleteThread(thread.id)
          onChanged()
        }}
      >
        🗑
      </button>
    </>
  )
}
