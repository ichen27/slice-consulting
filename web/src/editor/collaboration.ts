import * as Y from 'yjs'
import { getAccessToken } from '../api/client'
import { WebsocketProvider } from 'y-websocket'

export interface CollabSession {
  ydoc: Y.Doc
  provider: WebsocketProvider
  destroy: () => void
}

export function createCollabSession(
  docPath: string,
  clientId: string,
  user: { name: string; color: string },
): CollabSession {
  const ydoc = new Y.Doc()
  const wsUrl = `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/ws`
  const provider = new WebsocketProvider(wsUrl, docPath, ydoc, {
    params: { doc: docPath, client: clientId, token: getAccessToken() || '' },
  })
  provider.awareness.setLocalStateField('user', user)

  return {
    ydoc,
    provider,
    destroy: () => {
      provider.destroy()
      ydoc.destroy()
    },
  }
}

export function generateClientId(): string {
  return Math.random().toString(36).substring(2, 15)
}

const COLORS = [
  '#f44336', '#e91e63', '#9c27b0', '#673ab7',
  '#3f51b5', '#2196f3', '#009688', '#4caf50',
  '#ff9800', '#ff5722', '#795548', '#607d8b',
]

export function randomColor(): string {
  return COLORS[Math.floor(Math.random() * COLORS.length)]
}
