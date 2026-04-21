import type { FileEntry, FileStatus } from '../types'

let accessToken: string | null = null
let refreshToken: string | null = null

const TOKEN_KEY = 'slice_access_token'
const REFRESH_KEY = 'slice_refresh_token'

export function setTokens(access: string, refresh: string) {
  accessToken = access
  refreshToken = refresh
  localStorage.setItem(TOKEN_KEY, access)
  localStorage.setItem(REFRESH_KEY, refresh)
}

export function clearTokens() {
  accessToken = null
  refreshToken = null
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(REFRESH_KEY)
}

export function getAccessToken(): string | null {
  if (accessToken) return accessToken
  accessToken = localStorage.getItem(TOKEN_KEY)
  refreshToken = localStorage.getItem(REFRESH_KEY)
  return accessToken
}

async function refreshAccessToken(): Promise<boolean> {
  if (!refreshToken) {
    refreshToken = localStorage.getItem(REFRESH_KEY)
  }
  if (!refreshToken) return false

  try {
    const res = await fetch('/api/auth/refresh', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
    })
    if (!res.ok) return false
    const data = await res.json()
    setTokens(data.access_token, data.refresh_token || refreshToken!)
    return true
  } catch {
    return false
  }
}

export async function apiFetch(path: string, init?: RequestInit): Promise<Response> {
  const token = getAccessToken()
  const headers = new Headers(init?.headers)
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  let res = await fetch(path, { ...init, headers })

  // If 401, try refreshing the token
  if (res.status === 401) {
    const refreshed = await refreshAccessToken()
    if (refreshed) {
      headers.set('Authorization', `Bearer ${accessToken}`)
      res = await fetch(path, { ...init, headers })
    } else {
      // Token expired and can't refresh — clear and redirect to login
      clearTokens()
      window.location.href = '/'
      return res
    }
  }

  return res
}

export async function listFiles(dir: string): Promise<FileEntry[]> {
  const res = await apiFetch(`/api/files/${dir}`)
  if (!res.ok) throw new Error(`Failed to list files: ${res.status}`)
  return res.json()
}

export async function readFile(path: string): Promise<{ content: string; etag: string }> {
  const res = await apiFetch(`/api/files/${encodeURIComponent(path)}`)
  if (!res.ok) throw new Error(`Failed to read file: ${res.status}`)
  const content = await res.text()
  const etag = res.headers.get('ETag') || ''
  return { content, etag }
}

export async function writeFile(path: string, content: string, etag: string): Promise<string> {
  const res = await apiFetch(`/api/files/${encodeURIComponent(path)}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'text/plain',
      'If-Match': etag,
    },
    body: content,
  })
  if (!res.ok) throw new Error(`Failed to write file: ${res.status}`)
  return res.headers.get('ETag') || ''
}

export async function createFile(path: string, content: string = ''): Promise<void> {
  const res = await apiFetch(`/api/files/${encodeURIComponent(path)}`, {
    method: 'POST',
    headers: { 'Content-Type': 'text/plain' },
    body: content,
  })
  if (!res.ok) throw new Error(`Failed to create file: ${res.status}`)
}

export async function renameFile(oldPath: string, newPath: string): Promise<void> {
  const res = await apiFetch(`/api/files/${encodeURIComponent(oldPath)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ new_path: newPath }),
  })
  if (!res.ok) throw new Error(`Failed to rename: ${res.status}`)
}

export async function deleteFile(path: string): Promise<void> {
  const res = await apiFetch(`/api/files/${encodeURIComponent(path)}`, {
    method: 'DELETE',
  })
  if (!res.ok) throw new Error(`Failed to delete file: ${res.status}`)
}

export async function fileStatus(path: string): Promise<FileStatus> {
  const res = await apiFetch(`/api/files/${encodeURIComponent(path)}/status`)
  if (!res.ok) throw new Error(`Failed to get file status: ${res.status}`)
  return res.json()
}

export interface SearchResult {
  path: string
  snippet: string
  line: number
  score: number
}

export async function ingestFile(destDir: string, file: File): Promise<{ path: string; original: string }> {
  const formData = new FormData()
  formData.append('file', file)
  const res = await apiFetch(`/api/files/${encodeURIComponent(destDir)}/ingest`, {
    method: 'POST',
    body: formData,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'ingest failed' }))
    throw new Error(err.error || `Ingest failed: ${res.status}`)
  }
  return res.json()
}

export interface ApiToken {
  id: number
  name: string
  created_at: string
  last_used_at: string | null
}

export async function listTokens(): Promise<ApiToken[]> {
  const res = await apiFetch('/api/tokens')
  if (!res.ok) throw new Error(`Failed to list tokens: ${res.status}`)
  return res.json()
}

export async function createToken(name: string): Promise<{ token: string; name: string }> {
  const res = await apiFetch('/api/tokens', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  })
  if (!res.ok) throw new Error(`Failed to create token: ${res.status}`)
  return res.json()
}

export async function deleteToken(id: number): Promise<void> {
  const res = await apiFetch(`/api/tokens/${id}`, { method: 'DELETE' })
  if (!res.ok) throw new Error(`Failed to delete token: ${res.status}`)
}

export async function searchFiles(query: string, scope?: string): Promise<SearchResult[]> {
  const params = new URLSearchParams({ q: query })
  if (scope) params.set('scope', scope)
  const resp = await apiFetch(`/api/search?${params}`)
  if (!resp.ok) throw new Error(`Search failed: ${resp.status}`)
  return resp.json()
}
