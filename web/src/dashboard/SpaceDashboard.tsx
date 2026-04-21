import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import {
  getSpace,
  getIndex,
  getStats,
  type SpaceDetail,
  type IndexResult,
  type SpaceStats,
  type IndexKind,
  type DashboardSettings,
} from './api'
import { WidgetCard } from './WidgetCard'
import { ClientsList, ConsultantsList, CalendarList, WorkLogsList } from './widgets'
import { RebuildButton } from './RebuildButton'

const KINDS: IndexKind[] = ['clients', 'consultants', 'calendar', 'work-logs']

export function SpaceDashboard() {
  const { spaceId = '' } = useParams()
  const [detail, setDetail] = useState<SpaceDetail | null>(null)
  const [stats, setStats] = useState<SpaceStats | null>(null)
  const [indexes, setIndexes] = useState<Record<IndexKind, IndexResult | null>>({
    clients: null, consultants: null, calendar: null, 'work-logs': null,
  })
  const [err, setErr] = useState<string | null>(null)

  async function reload() {
    try {
      const [d, s, ...idx] = await Promise.all([
        getSpace(spaceId),
        getStats(spaceId),
        ...KINDS.map(k => getIndex(spaceId, k)),
      ])
      setDetail(d)
      setStats(s)
      const map = {} as Record<IndexKind, IndexResult>
      KINDS.forEach((k, i) => { map[k] = idx[i] })
      setIndexes(map)
    } catch (e) {
      setErr(String(e))
    }
  }

  useEffect(() => { reload() /* eslint-disable-next-line react-hooks/exhaustive-deps */ }, [spaceId])

  if (err) return <div style={{ padding: 40, color: '#ef4444' }}>{err}</div>
  if (!detail) return <div style={{ padding: 40, color: '#64748b' }}>Loading…</div>

  const { space, settings } = detail
  const stale = isStale(settings, stats)

  return (
    <div style={{ padding: '40px 40px', maxWidth: 1200, margin: '0 auto' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 6 }}>
        <Link to="/" style={{ fontSize: 13, color: '#6366f1', textDecoration: 'none' }}>← All spaces</Link>
      </div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-end', marginBottom: 28 }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 28, fontWeight: 600, color: '#0f172a' }}>{space.Name}</h1>
          <div style={{ color: '#64748b', fontSize: 13, marginTop: 4 }}>
            {space.Kind} space · {space.Role}
            {settings.last_rebuild_at && settings.last_rebuild_at !== '0001-01-01T00:00:00Z' && (
              <> · last rebuilt {new Date(settings.last_rebuild_at).toLocaleString()}
                {settings.last_rebuild_status === 'error' && <span style={{ color: '#ef4444' }}> (error)</span>}
              </>
            )}
          </div>
        </div>
        <div style={{ display: 'flex', gap: 10 }}>
          <Link to={`/w/${spaceId}/notes`} style={{
            padding: '8px 14px', background: '#fff', border: '1px solid #e2e8f0', borderRadius: 8,
            fontSize: 13, fontWeight: 500, color: '#475569', textDecoration: 'none',
          }}>Open deep view</Link>
          <RebuildButton spaceId={spaceId} onDone={() => reload()} />
        </div>
      </div>

      {stats && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, marginBottom: 20 }}>
          <StatCard label="Notes" value={String(stats.note_count)} />
          <StatCard label="Clients" value={String(stats.entity_counts?.clients || 0)} />
          <StatCard label="Consultants" value={String(stats.entity_counts?.consultants || 0)} />
          <StatCard label="Work logs" value={String(stats.entity_counts?.['work-logs'] || 0)} />
        </div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: 16 }}>
        <WidgetCard spaceId={spaceId} kind="clients" title="Clients" count={indexes.clients?.entities.length || 0} stale={stale}>
          {indexes.clients && <ClientsList entities={indexes.clients.entities} />}
        </WidgetCard>
        <WidgetCard spaceId={spaceId} kind="consultants" title="Consultants" count={indexes.consultants?.entities.length || 0} stale={stale}>
          {indexes.consultants && <ConsultantsList entities={indexes.consultants.entities} />}
        </WidgetCard>
        <WidgetCard spaceId={spaceId} kind="calendar" title="Calendar" count={indexes.calendar?.entities.length || 0} stale={stale}>
          {indexes.calendar && <CalendarList entities={indexes.calendar.entities} />}
        </WidgetCard>
        <WidgetCard spaceId={spaceId} kind="work-logs" title="Work Logs" count={indexes['work-logs']?.entities.length || 0} stale={stale}>
          {indexes['work-logs'] && <WorkLogsList entities={indexes['work-logs'].entities} />}
        </WidgetCard>
      </div>
    </div>
  )
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <div style={{ background: '#fff', border: '1px solid #e2e8f0', borderRadius: 12, padding: 16 }}>
      <div style={{ fontSize: 12, color: '#64748b', marginBottom: 4 }}>{label}</div>
      <div style={{ fontSize: 22, fontWeight: 600, color: '#0f172a' }}>{value}</div>
    </div>
  )
}

function isStale(settings: DashboardSettings, stats: SpaceStats | null): boolean {
  if (!stats || !stats.last_note_saved) return false
  if (!settings.last_rebuild_at || settings.last_rebuild_at === '0001-01-01T00:00:00Z') return stats.note_count > 0
  return new Date(stats.last_note_saved).getTime() > new Date(settings.last_rebuild_at).getTime()
}
