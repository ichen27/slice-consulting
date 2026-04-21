import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { listSpaces, createSpace, type Space } from './api'

export function DashboardHome() {
  const [spaces, setSpaces] = useState<Space[]>([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState<string | null>(null)
  const navigate = useNavigate()

  useEffect(() => {
    listSpaces()
      .then(s => setSpaces(s || []))
      .catch(e => setErr(String(e)))
      .finally(() => setLoading(false))
  }, [])

  async function handleCreate() {
    const name = window.prompt('Name for the new team space?')
    if (!name) return
    try {
      const space = await createSpace(name)
      setSpaces(prev => [...prev, { ...space, CreatedAt: new Date().toISOString(), CreatedBy: '', Role: 'owner' } as Space])
      navigate(`/w/${space.ID}`)
    } catch (e) {
      setErr(String(e))
    }
  }

  if (loading) return <div style={{ padding: 40, color: '#64748b' }}>Loading…</div>

  return (
    <div style={{ padding: '48px 40px', maxWidth: 1100, margin: '0 auto' }}>
      <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', marginBottom: 28 }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 28, fontWeight: 600, color: '#0f172a' }}>Your teams</h1>
          <p style={{ margin: '6px 0 0', color: '#64748b', fontSize: 14 }}>Jump into a team space or create a new one.</p>
        </div>
        <button
          onClick={handleCreate}
          style={{
            padding: '10px 18px',
            background: 'linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)',
            color: 'white',
            border: 'none',
            borderRadius: 10,
            fontWeight: 500,
            fontSize: 14,
            cursor: 'pointer',
            boxShadow: '0 2px 8px rgba(99, 102, 241, 0.3)',
          }}
        >
          + New team
        </button>
      </div>

      {err && <div style={{ color: '#ef4444', marginBottom: 16 }}>{err}</div>}

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(260px, 1fr))', gap: 16 }}>
        {spaces.map(s => (
          <Link
            key={s.ID}
            to={`/w/${s.ID}`}
            style={{
              textDecoration: 'none',
              color: 'inherit',
              padding: 20,
              background: '#ffffff',
              border: '1px solid #e2e8f0',
              borderRadius: 14,
              boxShadow: '0 1px 2px rgba(0,0,0,0.04)',
              transition: 'all 0.15s ease',
              display: 'block',
            }}
            onMouseEnter={e => { e.currentTarget.style.boxShadow = '0 4px 14px rgba(0,0,0,0.08)'; e.currentTarget.style.transform = 'translateY(-1px)' }}
            onMouseLeave={e => { e.currentTarget.style.boxShadow = '0 1px 2px rgba(0,0,0,0.04)'; e.currentTarget.style.transform = 'translateY(0)' }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 10 }}>
              <div style={{
                width: 36, height: 36, borderRadius: 10,
                background: gradientFor(s.Name),
                display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'white', fontWeight: 600,
              }}>
                {s.Name.charAt(0).toUpperCase()}
              </div>
              <div style={{ flex: 1 }}>
                <div style={{ fontWeight: 600, fontSize: 15, color: '#0f172a' }}>{s.Name}</div>
                <div style={{ fontSize: 12, color: '#94a3b8' }}>{s.Role || 'member'}</div>
              </div>
            </div>
            <div style={{ fontSize: 12, color: '#64748b' }}>Open dashboard →</div>
          </Link>
        ))}
        {spaces.length === 0 && (
          <div style={{ padding: 30, color: '#94a3b8', textAlign: 'center', gridColumn: '1 / -1' }}>
            No teams yet. Click "New team" to create one.
          </div>
        )}
      </div>
    </div>
  )
}

// gradientFor picks a stable gradient per space name so the cards are visually
// distinct without relying on a kind distinction.
function gradientFor(name: string): string {
  const palette = [
    'linear-gradient(135deg, #6366f1, #8b5cf6)',
    'linear-gradient(135deg, #10b981, #059669)',
    'linear-gradient(135deg, #f59e0b, #d97706)',
    'linear-gradient(135deg, #ec4899, #db2777)',
    'linear-gradient(135deg, #06b6d4, #0891b2)',
    'linear-gradient(135deg, #8b5cf6, #6d28d9)',
  ]
  let h = 0
  for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) >>> 0
  return palette[h % palette.length]
}
