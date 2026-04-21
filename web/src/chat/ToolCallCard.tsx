import { useState } from 'react'
import type { ToolResult } from './api'

interface Props {
  name: string
  args: Record<string, unknown>
  result?: ToolResult
  pending?: boolean
}

export function ToolCallCard({ name, args, result, pending }: Props) {
  const [open, setOpen] = useState(false)
  const label = (() => {
    if (name === 'write_file') return `Wrote ${String(args.path ?? '')}`
    if (name === 'read_file') return `Read ${String(args.path ?? '')}`
    if (name === 'list_files') return `Listed ${String(args.dir ?? '')}`
    if (name === 'delete_file') return `Deleted ${String(args.path ?? '')}`
    if (name === 'create_file') return `Created ${String(args.path ?? '')}`
    if (name === 'search') return `Searched "${String(args.query ?? '')}"`
    return name
  })()
  const isErr = !!result?.is_error
  const status = pending ? 'running…' : isErr ? 'error' : 'done'
  return (
    <div className={`tool-card ${isErr ? 'tool-card--error' : ''}`}>
      <div className="tool-card__header" onClick={() => setOpen((v) => !v)}>
        <span>{open ? '▾' : '▸'}</span>
        <span className="tool-card__name">{label}</span>
        <span className="tool-card__status">{status}</span>
      </div>
      {open && (
        <div className="tool-card__body">
          <div>args: {JSON.stringify(args, null, 2)}</div>
          {result && <div style={{ marginTop: 6 }}>result: {result.output}</div>}
        </div>
      )}
    </div>
  )
}
