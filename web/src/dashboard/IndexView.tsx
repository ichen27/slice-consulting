import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { getIndex, type IndexKind, type IndexResult } from './api'

const TITLES: Record<IndexKind, string> = {
  clients: 'Clients',
  consultants: 'Consultants',
  calendar: 'Calendar',
  'work-logs': 'Work Logs',
}

export function IndexView() {
  const { spaceId = '', kind = 'clients' } = useParams<{ spaceId: string; kind: IndexKind }>()
  const [res, setRes] = useState<IndexResult | null>(null)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    getIndex(spaceId, kind as IndexKind).then(setRes).catch(e => setErr(String(e)))
  }, [spaceId, kind])

  if (err) return <div style={{ padding: 40, color: '#ef4444' }}>{err}</div>
  if (!res) return <div style={{ padding: 40, color: '#64748b' }}>Loading…</div>

  const fieldKeys = Array.from(new Set(res.entities.flatMap(e => Object.keys(e.fields))))

  return (
    <div style={{ padding: 40, maxWidth: 1200, margin: '0 auto' }}>
      <Link to={`/w/${spaceId}`} style={{ fontSize: 13, color: '#177B70', textDecoration: 'none' }}>← Dashboard</Link>
      <h1 style={{ margin: '12px 0 20px', fontSize: 26, fontWeight: 600 }}>{TITLES[kind as IndexKind]}</h1>

      {res.warnings.length > 0 && (
        <div style={{ padding: 12, background: '#fef3c7', border: '1px solid #fde68a', borderRadius: 8, marginBottom: 16, fontSize: 13 }}>
          <strong>{res.warnings.length} warning(s):</strong>
          <ul style={{ margin: '6px 0 0', paddingLeft: 20 }}>
            {res.warnings.map((w, i) => <li key={i}>{w.entity}: {w.message}</li>)}
          </ul>
        </div>
      )}

      {res.entities.length === 0 ? (
        <div style={{ padding: 30, color: '#94a3b8', textAlign: 'center' }}>
          No entries yet. Add content in your notes and rebuild the dashboard.
        </div>
      ) : (
        <div style={{ overflowX: 'auto', border: '1px solid #e2e8f0', borderRadius: 10, background: '#fff' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
            <thead>
              <tr style={{ background: '#f8fafc' }}>
                <th style={th}>Name</th>
                {fieldKeys.map(k => <th key={k} style={th}>{k}</th>)}
              </tr>
            </thead>
            <tbody>
              {res.entities.map(e => (
                <tr key={e.name}>
                  <td style={{ ...td, fontWeight: 600 }}>{e.name}</td>
                  {fieldKeys.map(k => <td key={k} style={td}>{e.fields[k] || '—'}</td>)}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

const th: React.CSSProperties = { textAlign: 'left', padding: '10px 14px', borderBottom: '1px solid #e2e8f0', color: '#475569', fontWeight: 600 }
const td: React.CSSProperties = { padding: '10px 14px', borderBottom: '1px solid #f1f5f9', color: '#0f172a' }
