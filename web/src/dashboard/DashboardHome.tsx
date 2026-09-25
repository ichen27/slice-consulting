import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { listSpaces, createSpace, type Space } from './api'
import { searchFiles, readFile, type SearchResult } from '../api/client'
import { useAuth } from '../auth/AuthProvider'
import { EKBMark } from '../brand/EKBLogo'
import { TokensPanel } from '../settings/TokensPanel'
import './workspace.css'

export function DashboardHome() {
  const [spaces, setSpaces] = useState<Space[]>([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState('')
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<SearchResult[] | null>(null)
  const [searching, setSearching] = useState(false)
  const [source, setSource] = useState<{ path: string; content: string } | null>(null)
  const [tokens, setTokens] = useState(false)
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  useEffect(() => {
    listSpaces()
      .then((s) => setSpaces(s || []))
      .catch((e) => setErr(String(e)))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    if (!source) return
    function close(event: KeyboardEvent) {
      if (event.key === 'Escape') setSource(null)
    }
    window.addEventListener('keydown', close)
    return () => window.removeEventListener('keydown', close)
  }, [source])

  async function handleCreate() {
    const name = window.prompt('Name your knowledge workspace')
    if (!name?.trim()) return
    try {
      const space = await createSpace(name.trim())
      navigate(`/w/${space.ID}/notes`)
    } catch (e) {
      setErr(String(e))
    }
  }

  async function search(event: FormEvent) {
    event.preventDefault()
    if (!query.trim() || searching) return
    setSearching(true)
    setErr('')
    try {
      setResults(await searchFiles(query.trim()))
    } catch (e) {
      setErr(String(e))
    } finally {
      setSearching(false)
    }
  }

  async function openSource(path: string) {
    try {
      const file = await readFile(path)
      setSource({ path, content: file.content })
    } catch (e) {
      setErr(String(e))
    }
  }

  return (
    <div className="ekb-shell">
      <aside className="ekb-nav">
        <Link className="ekb-brand" to="/">
          <EKBMark size={34} />
          <span>
            EKB<span className="ekb-brand-sub">KNOWLEDGE SYSTEM</span>
          </span>
        </Link>
        <div className="ekb-nav-label">WORKSPACE</div>
        <a className="ekb-nav-link active" href="#knowledge">
          ⌘ <span>Knowledge overview</span>
        </a>
        <a className="ekb-nav-link" href="#workspaces">
          ▦ <span>Your workspaces</span>
          <span className="ekb-nav-count">{spaces.length}</span>
        </a>
        <button className="ekb-nav-link" onClick={() => setTokens(true)}>
          ⌁ <span>API access</span>
        </button>
        <div className="ekb-nav-bottom">
          <div className="ekb-nav-note">
            YOUR KNOWLEDGE. YOUR STACK.
            <p>Plain Markdown, a Go API, and an open protocol for your tools.</p>
          </div>
          <div className="ekb-user">
            <span className="ekb-avatar">{(user?.name || 'D')[0]}</span>
            <div>
              {user?.name || 'Developer'}
              <small>{user?.email}</small>
            </div>
            <button onClick={logout} aria-label="Sign out" title="Sign out">
              ↗
            </button>
          </div>
        </div>
      </aside>
      <main className="ekb-main" id="knowledge">
        <header className="ekb-topbar">
          <span>Enterprise Knowledge Base System</span>
          <span className="ekb-status">
            <i /> Workspace connected
          </span>
        </header>
        <div className="ekb-content">
          <div className="ekb-eyebrow">THE CONTEXT BEHIND YOUR CODE</div>
          <section className="ekb-hero">
            <div>
              <h1>
                Good answers start
                <br />
                with shared knowledge.
              </h1>
              <p>
                Bring your runbooks, decisions, and technical notes together.
                <br className="ekb-desktop" /> Find the source. Keep the context. Build from there.
              </p>
            </div>
            <div className="ekb-hero-mark" aria-hidden="true">
              <div>
                01<span>CAPTURE</span>
              </div>
              <div>
                02<span>CONNECT</span>
              </div>
              <div>
                03<span>RETRIEVE</span>
              </div>
            </div>
          </section>
          <form className="ekb-search" onSubmit={search}>
            <span aria-hidden="true">⌕</span>
            <input
              type="search"
              aria-label="Search knowledge"
              placeholder="Search your knowledge — try deployment rollback"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
            <button disabled={searching || !query.trim()}>
              {searching ? 'Searching…' : 'Search'} <span>↵</span>
            </button>
          </form>
          <div className="ekb-search-caption">
            Ranked retrieval <span>·</span> Source paths and line references <span>·</span> Markdown
            you own
          </div>
          {err && (
            <div className="ekb-error" role="alert">
              {err}
            </div>
          )}
          {results !== null && (
            <section className="ekb-results" aria-live="polite">
              <div className="ekb-section-heading">
                <h2>
                  Search results <span>{results.length}</span>
                </h2>
                <button className="ekb-text-button" onClick={() => setResults(null)}>
                  Clear results
                </button>
              </div>
              {results.length === 0 ? (
                <p className="ekb-muted">
                  No matching notes. Try a shorter query or add a document to your workspace.
                </p>
              ) : (
                results.map((result, index) => (
                  <button
                    className="ekb-result"
                    key={`${result.path}:${result.line}`}
                    onClick={() => openSource(result.path)}
                  >
                    <span className="ekb-result-rank">{String(index + 1).padStart(2, '0')}</span>
                    <span>
                      <strong>{result.path.split('/').pop()}</strong>
                      <small>
                        {result.path} · line {result.line}
                      </small>
                      <p>{result.snippet}</p>
                    </span>
                    <span className="ekb-result-arrow">↗</span>
                  </button>
                ))
              )}
            </section>
          )}
          <section id="workspaces">
            <div className="ekb-section-heading">
              <h2>
                Your workspaces <span>{spaces.length}</span>
              </h2>
              <button className="ekb-text-button" onClick={handleCreate}>
                + New workspace
              </button>
            </div>
            <div className="ekb-workspaces">
              {loading && <p className="ekb-muted">Loading workspaces…</p>}
              {spaces.map((space, index) => (
                <Link to={`/w/${space.ID}/notes`} className="ekb-space" key={space.ID}>
                  <div className="ekb-space-top">
                    <span className={`ekb-space-icon color-${index % 3}`}>▤</span>
                    <span className="ekb-tag">
                      {space.Kind === 'personal' ? 'PERSONAL' : 'TEAM'}
                    </span>
                  </div>
                  <h3>{space.Name}</h3>
                  <p>
                    {space.Kind === 'personal'
                      ? 'A place for your working notes and ideas.'
                      : 'A shared source of context for your team.'}
                  </p>
                  <div className="ekb-space-footer">
                    <span>{space.Role || 'member'} access</span>
                    <span>Open workspace →</span>
                  </div>
                </Link>
              ))}
              {!loading && spaces.length === 0 && (
                <button className="ekb-space ekb-empty" onClick={handleCreate}>
                  Create your first knowledge workspace →
                </button>
              )}
            </div>
          </section>
          <section className="ekb-principles">
            <article>
              <span>01 / FILES FIRST</span>
              <h3>Readable by default.</h3>
              <p>
                Your notes stay in Markdown. Inspect, version, export, and edit them with the tools
                you already use.
              </p>
            </article>
            <article>
              <span>02 / SOURCES INCLUDED</span>
              <h3>Context you can inspect.</h3>
              <p>
                Search returns the document path, matching passage, and line reference. Follow the
                evidence back to its source.
              </p>
            </article>
            <article>
              <span>03 / BUILT TO CONNECT</span>
              <h3>Ready for your agents.</h3>
              <p>
                Connect tools through the MCP interface and HTTP API. Keep the knowledge layer
                independent of your model.
              </p>
            </article>
          </section>
          <footer className="ekb-footer">
            <span>EKB / Enterprise Knowledge Base System</span>
            <span>Markdown → Search → Tools</span>
          </footer>
        </div>
      </main>
      {source && (
        <div className="ekb-modal-backdrop" onClick={() => setSource(null)}>
          <section
            className="ekb-source"
            role="dialog"
            aria-modal="true"
            aria-label="Source document"
            onClick={(e) => e.stopPropagation()}
          >
            <header>
              <div>
                <span className="ekb-eyebrow">SOURCE DOCUMENT</span>
                <h2>{source.path.split('/').pop()}</h2>
              </div>
              <button autoFocus onClick={() => setSource(null)} aria-label="Close source">
                ✕
              </button>
            </header>
            <div className="ekb-source-path">{source.path}</div>
            <pre>{source.content}</pre>
          </section>
        </div>
      )}
      {tokens && <TokensPanel onClose={() => setTokens(false)} />}
    </div>
  )
}
