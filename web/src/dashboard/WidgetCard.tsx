import { Link } from 'react-router-dom'
import type { ReactNode } from 'react'

export function WidgetCard({
  spaceId,
  kind,
  title,
  count,
  stale,
  children,
}: {
  spaceId: string
  kind: string
  title: string
  count: number
  stale?: boolean
  children: ReactNode
}) {
  return (
    <div style={{
      background: '#fff',
      border: '1px solid #e2e8f0',
      borderRadius: 14,
      padding: 20,
      boxShadow: '0 1px 2px rgba(0,0,0,0.04)',
      display: 'flex',
      flexDirection: 'column',
      gap: 12,
      minHeight: 220,
    }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <div style={{ fontWeight: 600, fontSize: 15, color: '#0f172a' }}>{title}</div>
          <span style={{ fontSize: 12, color: '#94a3b8' }}>{count}</span>
          {stale && <span style={{ fontSize: 11, padding: '2px 6px', background: '#fef3c7', color: '#92400e', borderRadius: 4 }}>stale</span>}
        </div>
        <Link to={`/w/${spaceId}/${kind}`} style={{ fontSize: 12, color: '#177B70', textDecoration: 'none' }}>View all →</Link>
      </div>
      <div style={{ flex: 1 }}>{children}</div>
    </div>
  )
}
