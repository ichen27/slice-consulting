import { useState } from 'react'
import { rebuildSpace, type DashboardSettings } from './api'

export function RebuildButton({ spaceId, onDone }: { spaceId: string; onDone?: (s: DashboardSettings) => void }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)

  async function go() {
    setBusy(true)
    setErr(null)
    try {
      const s = await rebuildSpace(spaceId)
      onDone?.(s)
    } catch (e) {
      setErr(String(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div style={{ display: 'inline-flex', alignItems: 'center', gap: 10 }}>
      <button
        onClick={go}
        disabled={busy}
        style={{
          padding: '8px 14px',
          background: busy ? '#cbd5e1' : '#0f172a',
          color: 'white',
          border: 'none',
          borderRadius: 8,
          fontWeight: 500,
          fontSize: 13,
          cursor: busy ? 'wait' : 'pointer',
        }}
      >
        {busy ? 'Rebuilding…' : 'Rebuild dashboard'}
      </button>
      {err && <span style={{ fontSize: 12, color: '#ef4444' }}>{err}</span>}
    </div>
  )
}
