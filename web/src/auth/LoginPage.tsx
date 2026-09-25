import { useEffect, useState } from 'react'
import { EKBMark } from '../brand/EKBLogo'

interface Providers {
  google: boolean
  github: boolean
  development: boolean
}

export function LoginPage() {
  const [providers, setProviders] = useState<Providers | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    const controller = new AbortController()
    fetch('/api/auth/providers', { signal: controller.signal })
      .then((response) => {
        if (!response.ok)
          throw new Error('Unable to load sign-in methods. Check that the EKB server is running.')
        return response.json()
      })
      .then(setProviders)
      .catch((error) => {
        if (!controller.signal.aborted) setError(error.message)
      })
    return () => controller.abort()
  }, [])

  const configured = providers && (providers.google || providers.github || providers.development)

  return (
    <main
      style={{
        minHeight: '100vh',
        display: 'grid',
        placeItems: 'center',
        background: '#f4f8f7',
        padding: 24,
      }}
    >
      <section
        style={{
          width: '100%',
          maxWidth: 430,
          background: '#fff',
          border: '1px solid #e1e8e9',
          borderRadius: 16,
          padding: '40px 34px',
          boxShadow: '0 12px 40px #142d3608',
        }}
      >
        <EKBMark size={48} />
        <div style={{ fontSize: 10, color: '#177b70', letterSpacing: '0.16em', marginTop: 24 }}>
          YOUR KNOWLEDGE. YOUR STACK.
        </div>
        <h1
          style={{
            fontSize: 27,
            letterSpacing: '-.8px',
            fontWeight: 600,
            lineHeight: 1.2,
            margin: '13px 0',
          }}
        >
          Enterprise Knowledge
          <br />
          Base System
        </h1>
        <p style={{ fontSize: 13, color: '#71818a', lineHeight: 1.8, marginBottom: 27 }}>
          Sign in to explore your team's runbooks, decisions, and technical notes.
        </p>
        {!providers && !error && (
          <p style={{ color: '#71818a', fontSize: 13 }}>Loading sign-in methods…</p>
        )}
        {error && (
          <p role="alert" style={{ color: '#a34635', fontSize: 13, lineHeight: 1.7 }}>
            {error}
          </p>
        )}
        {providers?.google && (
          <a href="/api/auth/google/login" style={buttonStyle}>
            Continue with Google <span>↗</span>
          </a>
        )}
        {providers?.github && (
          <a href="/api/auth/github/login" style={buttonStyle}>
            Continue with GitHub <span>↗</span>
          </a>
        )}
        {providers?.development && (
          <>
            <a
              href="/api/auth/dev-login"
              style={{
                ...buttonStyle,
                color: '#fff',
                background: '#177b70',
                borderColor: '#177b70',
              }}
            >
              Local demo login <span>→</span>
            </a>
            <p style={{ fontSize: 11, color: '#879892', lineHeight: 1.7, marginTop: 13 }}>
              Development mode is enabled on this server.
            </p>
          </>
        )}
        {providers && !configured && (
          <p role="status" style={{ fontSize: 13, lineHeight: 1.8, color: '#71818a' }}>
            No sign-in method is configured. Configure Google or GitHub OAuth on the server, or use{' '}
            <code>make demo</code> for a local evaluation.
          </p>
        )}
      </section>
    </main>
  )
}

const buttonStyle: React.CSSProperties = {
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'space-between',
  width: '100%',
  padding: '13px 16px',
  marginTop: 10,
  border: '1px solid #dce6e4',
  borderRadius: 7,
  background: '#fff',
  textDecoration: 'none',
  color: '#244a4b',
  fontSize: 13,
}
