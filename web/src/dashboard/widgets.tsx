import type { IndexEntity } from './api'

// Shared empty-state.
function Empty({ label }: { label: string }) {
  return <div style={{ fontSize: 13, color: '#94a3b8', padding: '8px 0' }}>{label}</div>
}

export function ClientsList({ entities }: { entities: IndexEntity[] }) {
  if (entities.length === 0) return <Empty label="No clients yet. Mention one in a note and rebuild." />
  return (
    <ul style={{ margin: 0, padding: 0, listStyle: 'none', display: 'flex', flexDirection: 'column', gap: 8 }}>
      {entities.slice(0, 5).map(e => (
        <li key={e.name} style={{ display: 'flex', justifyContent: 'space-between', fontSize: 13 }}>
          <span style={{ color: '#0f172a', fontWeight: 500 }}>{e.name}</span>
          <span style={{ color: '#64748b' }}>{e.fields['Status'] || '—'}</span>
        </li>
      ))}
    </ul>
  )
}

export function ConsultantsList({ entities }: { entities: IndexEntity[] }) {
  if (entities.length === 0) return <Empty label="No consultants yet." />
  return (
    <ul style={{ margin: 0, padding: 0, listStyle: 'none', display: 'flex', flexDirection: 'column', gap: 8 }}>
      {entities.slice(0, 5).map(e => (
        <li key={e.name} style={{ fontSize: 13 }}>
          <span style={{ color: '#0f172a', fontWeight: 500 }}>{e.name}</span>
          <span style={{ color: '#64748b' }}> · {e.fields['Role'] || '—'}</span>
        </li>
      ))}
    </ul>
  )
}

export function CalendarList({ entities }: { entities: IndexEntity[] }) {
  if (entities.length === 0) return <Empty label="No upcoming events." />
  const sorted = [...entities].sort((a, b) => (a.fields['When'] || '').localeCompare(b.fields['When'] || ''))
  return (
    <ul style={{ margin: 0, padding: 0, listStyle: 'none', display: 'flex', flexDirection: 'column', gap: 8 }}>
      {sorted.slice(0, 5).map(e => {
        const when = e.fields['When'] || ''
        const d = when ? new Date(when) : null
        const label = d && !isNaN(d.getTime()) ? d.toLocaleDateString(undefined, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' }) : when
        return (
          <li key={e.name} style={{ fontSize: 13 }}>
            <span style={{ color: '#64748b', minWidth: 90, display: 'inline-block' }}>{label}</span>
            <span style={{ color: '#0f172a', fontWeight: 500 }}>{e.name}</span>
          </li>
        )
      })}
    </ul>
  )
}

export function WorkLogsList({ entities }: { entities: IndexEntity[] }) {
  if (entities.length === 0) return <Empty label="No work logged yet." />
  const totalHours = entities.reduce((sum, e) => sum + parseFloat(e.fields['Hours'] || '0') || 0, 0)
  return (
    <div>
      <div style={{ fontSize: 24, fontWeight: 600, color: '#0f172a' }}>{totalHours.toFixed(1)}h</div>
      <div style={{ fontSize: 12, color: '#64748b', marginBottom: 8 }}>Total logged</div>
      <ul style={{ margin: 0, padding: 0, listStyle: 'none', display: 'flex', flexDirection: 'column', gap: 6 }}>
        {entities.slice(0, 3).map(e => (
          <li key={e.name} style={{ fontSize: 13, display: 'flex', justifyContent: 'space-between' }}>
            <span style={{ color: '#0f172a' }}>{e.fields['Consultant'] || '?'} → {e.fields['Client'] || '?'}</span>
            <span style={{ color: '#64748b' }}>{e.fields['Hours'] || '0'}h</span>
          </li>
        ))}
      </ul>
    </div>
  )
}
