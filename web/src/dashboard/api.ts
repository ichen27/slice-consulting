import { apiFetch } from '../api/client'

export type SpaceKind = 'personal' | 'shared'

export interface Space {
  ID: string
  Slug: string
  Name: string
  Kind: SpaceKind
  CreatedBy: string
  CreatedAt: string
  Role: string
}

export interface DashboardSettings {
  auto_rebuild: boolean
  last_rebuild_at: string
  last_rebuild_status: '' | 'ok' | 'partial' | 'error'
  last_rebuild_error?: string
  tokens_used?: number
}

export interface SpaceDetail {
  space: Space
  settings: DashboardSettings
}

export type IndexKind = 'clients' | 'consultants' | 'calendar' | 'work-logs'

export interface IndexEntity {
  name: string
  fields: Record<string, string>
  summary?: string
  source_notes?: string[]
}

export interface IndexWarning {
  entity: string
  message: string
}

export interface IndexResult {
  kind: IndexKind
  entities: IndexEntity[]
  warnings: IndexWarning[]
}

export interface SpaceStats {
  note_count: number
  last_note_saved: string
  entity_counts: Record<IndexKind, number>
}

export async function listSpaces(): Promise<Space[]> {
  const res = await apiFetch('/api/spaces')
  if (!res.ok) throw new Error(`listSpaces: ${res.status}`)
  return res.json()
}

export async function createSpace(name: string, slug?: string): Promise<Space> {
  const res = await apiFetch('/api/spaces', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, slug }),
  })
  if (!res.ok) throw new Error(`createSpace: ${res.status}`)
  // Creation returns lowercase JSON keys; listing uses the database model keys.
  const created = await res.json()
  return { ID: created.id, Slug: created.slug, Name: created.name, Kind: created.kind, Role: 'owner', CreatedAt: '', CreatedBy: '' }
}

export async function getSpace(id: string): Promise<SpaceDetail> {
  const res = await apiFetch(`/api/spaces/${id}`)
  if (!res.ok) throw new Error(`getSpace: ${res.status}`)
  return res.json()
}

export async function getIndex(id: string, kind: IndexKind): Promise<IndexResult> {
  const res = await apiFetch(`/api/spaces/${id}/index/${kind}`)
  if (!res.ok) throw new Error(`getIndex: ${res.status}`)
  return res.json()
}

export async function rebuildSpace(id: string): Promise<DashboardSettings> {
  const res = await apiFetch(`/api/spaces/${id}/rebuild`, { method: 'POST' })
  if (!res.ok) throw new Error(`rebuild: ${res.status}`)
  return res.json()
}

export async function getStats(id: string): Promise<SpaceStats> {
  const res = await apiFetch(`/api/spaces/${id}/stats`)
  if (!res.ok) throw new Error(`stats: ${res.status}`)
  return res.json()
}

export function notesRoot(spaceID: string): string {
  return `spaces/${spaceID}/notes`
}
