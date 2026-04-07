import { useState, useEffect } from 'react'
import type { WebsocketProvider } from 'y-websocket'

interface AwarenessUser {
  name: string
  color: string
}

interface PresenceBarProps {
  provider: WebsocketProvider | null
}

export function PresenceBar({ provider }: PresenceBarProps) {
  const [users, setUsers] = useState<AwarenessUser[]>([])

  useEffect(() => {
    if (!provider) return

    const updateUsers = () => {
      const states = provider.awareness.getStates()
      const others: AwarenessUser[] = []
      states.forEach((state, clientId) => {
        // Skip self
        if (clientId === provider.awareness.clientID) return
        if (state.user) {
          others.push(state.user as AwarenessUser)
        }
      })
      setUsers(others)
    }

    provider.awareness.on('change', updateUsers)
    updateUsers()

    return () => {
      provider.awareness.off('change', updateUsers)
    }
  }, [provider])

  if (users.length === 0) return null

  return (
    <div style={{
      display: 'flex',
      alignItems: 'center',
      gap: 6,
      padding: '4px 0',
    }}>
      <span style={{ fontSize: 12, color: '#888', marginRight: 4 }}>
        {users.length} collaborator{users.length !== 1 ? 's' : ''}:
      </span>
      {users.map((user, i) => (
        <div
          key={i}
          title={user.name}
          style={{
            width: 28,
            height: 28,
            borderRadius: '50%',
            background: user.color,
            color: '#fff',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            fontSize: 11,
            fontWeight: 600,
            border: '2px solid #fff',
            boxShadow: '0 1px 3px rgba(0,0,0,0.15)',
          }}
        >
          {getInitials(user.name)}
        </div>
      ))}
    </div>
  )
}

function getInitials(name: string): string {
  const parts = name.trim().split(/\s+/)
  if (parts.length >= 2) {
    return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase()
  }
  return (name[0] || '?').toUpperCase()
}
