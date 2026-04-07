const buttonStyle: React.CSSProperties = {
  display: 'block',
  width: 280,
  padding: '12px 16px',
  marginBottom: 12,
  fontSize: 15,
  border: '1px solid #ddd',
  borderRadius: 8,
  background: '#fff',
  cursor: 'pointer',
  textAlign: 'center',
  textDecoration: 'none',
  color: '#333',
}

export function LoginPage() {
  return (
    <div style={{
      display: 'flex',
      flexDirection: 'column',
      alignItems: 'center',
      justifyContent: 'center',
      height: '100vh',
      background: '#f8f9fa',
    }}>
      <h1 style={{ fontSize: 28, marginBottom: 8 }}>Slice Consulting</h1>
      <p style={{ color: '#666', marginBottom: 32 }}>Sign in to access your workspace</p>
      <a href="/api/auth/google" style={buttonStyle}>
        Sign in with Google
      </a>
      <a href="/api/auth/github" style={buttonStyle}>
        Sign in with GitHub
      </a>
    </div>
  )
}
