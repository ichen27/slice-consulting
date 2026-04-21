import { useEffect, useState } from 'react'
import { listTokens, createToken, deleteToken, type ApiToken } from '../api/client'

export function TokensPanel({ onClose }: { onClose: () => void }) {
  const [tokens, setTokens] = useState<ApiToken[]>([])
  const [loading, setLoading] = useState(true)
  const [newName, setNewName] = useState('')
  const [justCreated, setJustCreated] = useState<{ token: string; name: string } | null>(null)
  const [copied, setCopied] = useState(false)
  const [creating, setCreating] = useState(false)

  async function refresh() {
    try {
      const list = await listTokens()
      setTokens(list)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { void refresh() }, [])

  async function handleCreate() {
    const name = newName.trim() || 'MCP token'
    setCreating(true)
    try {
      const r = await createToken(name)
      setJustCreated(r)
      setNewName('')
      await refresh()
    } finally {
      setCreating(false)
    }
  }

  async function handleDelete(id: number) {
    if (!confirm('Revoke this token? Any agent using it will be logged out.')) return
    await deleteToken(id)
    await refresh()
  }

  async function copyPlaintext() {
    if (!justCreated) return
    await navigator.clipboard.writeText(justCreated.token)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  return (
    <div style={{
      position: 'fixed', inset: 0, background: 'rgba(15,23,42,0.4)',
      display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100,
    }} onClick={onClose}>
      <div
        onClick={e => e.stopPropagation()}
        style={{
          width: 560, maxHeight: '80vh', overflowY: 'auto',
          background: '#fff', borderRadius: 12, padding: 24,
          boxShadow: '0 20px 60px rgba(15,23,42,0.25)',
        }}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <h2 style={{ margin: 0, fontSize: 17, fontWeight: 600, color: '#0f172a' }}>API Tokens</h2>
          <button onClick={onClose} style={{
            background: 'transparent', border: 'none', cursor: 'pointer',
            color: '#94a3b8', fontSize: 20, lineHeight: 1,
          }}>×</button>
        </div>

        <p style={{ fontSize: 13, color: '#64748b', marginTop: 0, marginBottom: 16 }}>
          Paste a token into your MCP client config as <code style={{ background: '#f1f5f9', padding: '1px 5px', borderRadius: 4 }}>SLICE_API_KEY</code>. Agents using this token can read and write only your files and the shared directory.
        </p>

        {justCreated ? (
          <div style={{
            background: '#ecfdf5', border: '1px solid #a7f3d0', borderRadius: 8,
            padding: 14, marginBottom: 16,
          }}>
            <div style={{ fontSize: 12, color: '#065f46', fontWeight: 500, marginBottom: 6 }}>
              Token created — copy it now. You won't see it again.
            </div>
            <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
              <code style={{
                flex: 1, fontFamily: 'ui-monospace, monospace', fontSize: 12,
                background: '#fff', padding: '8px 10px', borderRadius: 6,
                border: '1px solid #d1fae5', wordBreak: 'break-all',
              }}>{justCreated.token}</code>
              <button onClick={copyPlaintext} style={{
                padding: '8px 12px', fontSize: 12, fontWeight: 500,
                background: '#10b981', color: '#fff', border: 'none',
                borderRadius: 6, cursor: 'pointer',
              }}>{copied ? 'Copied' : 'Copy'}</button>
            </div>
            <button
              onClick={() => setJustCreated(null)}
              style={{
                marginTop: 10, background: 'transparent', border: 'none',
                color: '#059669', fontSize: 12, cursor: 'pointer', padding: 0,
              }}
            >I've saved it — dismiss</button>
          </div>
        ) : (
          <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
            <input
              value={newName}
              onChange={e => setNewName(e.target.value)}
              onKeyDown={e => { if (e.key === 'Enter') void handleCreate() }}
              placeholder="Token name (e.g. Claude on laptop)"
              style={{
                flex: 1, padding: '8px 12px', fontSize: 13,
                border: '1px solid #e2e8f0', borderRadius: 7, outline: 'none',
              }}
            />
            <button
              onClick={handleCreate}
              disabled={creating}
              style={{
                padding: '8px 16px', fontSize: 13, fontWeight: 500,
                background: 'linear-gradient(135deg, #F29A2E 0%, #E07A1F 100%)',
                color: '#fff', border: 'none', borderRadius: 7,
                cursor: creating ? 'wait' : 'pointer',
                opacity: creating ? 0.6 : 1,
              }}
            >{creating ? 'Creating…' : 'Create token'}</button>
          </div>
        )}

        <div style={{ borderTop: '1px solid #f1f5f9', paddingTop: 16 }}>
          {loading && <div style={{ fontSize: 13, color: '#94a3b8' }}>Loading…</div>}
          {!loading && tokens.length === 0 && (
            <div style={{ fontSize: 13, color: '#cbd5e1', fontStyle: 'italic' }}>No tokens yet.</div>
          )}
          {tokens.map(t => (
            <div key={t.id} style={{
              display: 'flex', justifyContent: 'space-between', alignItems: 'center',
              padding: '10px 0', borderBottom: '1px solid #f8fafc',
            }}>
              <div>
                <div style={{ fontSize: 13, fontWeight: 500, color: '#1e293b' }}>{t.name}</div>
                <div style={{ fontSize: 11, color: '#94a3b8', marginTop: 2 }}>
                  Created {new Date(t.created_at).toLocaleDateString()}
                  {t.last_used_at && ` · Last used ${new Date(t.last_used_at).toLocaleDateString()}`}
                </div>
              </div>
              <button
                onClick={() => handleDelete(t.id)}
                style={{
                  padding: '5px 10px', fontSize: 12, fontWeight: 500,
                  background: '#fef2f2', color: '#ef4444',
                  border: '1px solid #fecaca', borderRadius: 6, cursor: 'pointer',
                }}
              >Revoke</button>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
