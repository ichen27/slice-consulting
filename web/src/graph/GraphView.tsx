import { useEffect, useRef, useState, useMemo, useCallback } from 'react'
import ForceGraph2D, { ForceGraphMethods } from 'react-force-graph-2d'
import * as d3 from 'd3'
import { apiFetch } from '../api/client'

interface GraphNode {
  id: string
  label: string
  group: string
  links: number
  community: number
  file_type?: string
  folder: string
  topGroup: string
  x?: number
  y?: number
  vx?: number
  vy?: number
  fx?: number
  fy?: number
}

interface GraphEdge {
  source: string | GraphNode
  target: string | GraphNode
  relation: string
  confidence: string
  confidence_score: number
}

interface CommunityInfo {
  id: number
  label: string
  nodes: string[]
  cohesion: number
}

interface GraphData {
  nodes: { id: string; label: string; group: string; links: number; community: number; file_type?: string }[]
  edges: { source: string; target: string; relation: string; confidence: string; confidence_score: number }[]
  communities: CommunityInfo[]
}

interface GraphViewProps {
  scope: string
  onSelectFile: (path: string) => void
}

const PALETTE = [
  '#6366f1', '#8b5cf6', '#a855f7', '#ec4899',
  '#f43f5e', '#ef4444', '#f97316', '#f59e0b',
  '#eab308', '#84cc16', '#22c55e', '#10b981',
  '#14b8a6', '#06b6d4', '#0ea5e9', '#3b82f6',
  '#2563eb', '#7c3aed', '#c026d3', '#d946ef',
  '#e11d48', '#fb923c', '#34d399', '#38bdf8',
]

const RELATION_STYLES: Record<string, { color: string; dash: number[]; width: number }> = {
  references: { color: '#6366f1', dash: [], width: 1.5 },
  conceptually_related_to: { color: '#f59e0b', dash: [4, 3], width: 1 },
  shares_data_with: { color: '#94a3b8', dash: [2, 2], width: 0.6 },
  calls: { color: '#ef4444', dash: [], width: 1.5 },
  implements: { color: '#22c55e', dash: [], width: 1.5 },
  cites: { color: '#8b5cf6', dash: [6, 3], width: 1.2 },
  semantically_similar_to: { color: '#f97316', dash: [4, 3], width: 1 },
}

function getRelationStyle(relation: string) {
  return RELATION_STYLES[relation] || { color: '#cbd5e1', dash: [] as number[], width: 0.8 }
}

function hexToRgba(hex: string, alpha: number): string {
  const h = hex.replace('#', '')
  const r = parseInt(h.substring(0, 2), 16)
  const g = parseInt(h.substring(2, 4), 16)
  const b = parseInt(h.substring(4, 6), 16)
  return `rgba(${r},${g},${b},${alpha})`
}

export function GraphView({ scope, onSelectFile }: GraphViewProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const fgRef = useRef<ForceGraphMethods<GraphNode, GraphEdge> | undefined>(undefined)
  const [data, setData] = useState<GraphData | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [hoveredNode, setHoveredNode] = useState<{ label: string; community: string; edges: string[] } | null>(null)
  const [hoveredId, setHoveredId] = useState<string | null>(null)
  const [zoomLevel, setZoomLevel] = useState(1)
  const [colorBy, setColorBy] = useState<'community' | 'folder'>('community')
  const [dims, setDims] = useState<{ w: number; h: number } | null>(null)

  useEffect(() => {
    apiFetch(`/api/graph?scope=${encodeURIComponent(scope)}`)
      .then(r => r.json())
      .then(d => setData(d))
      .catch(e => setError(e.message))
  }, [scope])

  // Track container size
  useEffect(() => {
    if (!containerRef.current) return
    const el = containerRef.current
    const update = () => {
      const w = el.clientWidth
      const h = el.clientHeight
      if (w > 0 && h > 0) setDims({ w, h })
    }
    update()
    const ro = new ResizeObserver(update)
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  // Enrich nodes with folder/topGroup
  const enriched = useMemo(() => {
    if (!data) return null
    const nodes: GraphNode[] = data.nodes.map(n => {
      let rel = n.id
      if (rel.startsWith(scope + '/')) rel = rel.slice(scope.length + 1)
      const parts = rel.split('/')
      return {
        ...n,
        folder: parts.slice(0, -1).join('/'),
        topGroup: parts[0],
      }
    })
    const edges: GraphEdge[] = data.edges.map(e => ({ ...e }))
    return { nodes, edges }
  }, [data, scope])

  // Community color map
  const communityColors = useMemo(() => {
    if (!enriched) return new Map<number, string>()
    const map = new Map<number, string>()
    const ids = Array.from(new Set(enriched.nodes.map(n => n.community))).sort()
    ids.forEach((id, i) => map.set(id, PALETTE[i % PALETTE.length]))
    return map
  }, [enriched])

  // Folder color map
  const folderColors = useMemo(() => {
    if (!enriched) return new Map<string, string>()
    const map = new Map<string, string>()
    const folders = Array.from(new Set(enriched.nodes.map(n => n.folder))).sort()
    folders.forEach((f, i) => map.set(f, PALETTE[i % PALETTE.length]))
    return map
  }, [enriched])

  const getNodeColor = useCallback((node: GraphNode): string => {
    if (colorBy === 'community') {
      return communityColors.get(node.community) || '#94a3b8'
    }
    return folderColors.get(node.folder) || '#94a3b8'
  }, [colorBy, communityColors, folderColors])

  // Adjacency for hover highlight
  const adjacency = useMemo(() => {
    const map = new Map<string, Set<string>>()
    if (!enriched) return map
    for (const e of enriched.edges) {
      const s = typeof e.source === 'string' ? e.source : e.source.id
      const t = typeof e.target === 'string' ? e.target : e.target.id
      if (!map.has(s)) map.set(s, new Set())
      if (!map.has(t)) map.set(t, new Set())
      map.get(s)!.add(t)
      map.get(t)!.add(s)
    }
    return map
  }, [enriched])

  const communityMap = useMemo(() => {
    const m = new Map<number, CommunityInfo>()
    if (data?.communities) for (const c of data.communities) m.set(c.id, c)
    return m
  }, [data])

  // Seed community centers and configure forces
  useEffect(() => {
    const fg = fgRef.current
    if (!fg || !enriched || !dims) return

    const width = dims.w
    const height = dims.h

    const comms = Array.from(new Set(enriched.nodes.map(n => n.community)))
    const commCenters = new Map<number, { x: number; y: number }>()
    const cols = Math.ceil(Math.sqrt(comms.length))
    const cellW = width / (cols + 1)
    const cellH = height / (Math.ceil(comms.length / cols) + 1)
    comms.forEach((c, i) => {
      const col = i % cols
      const row = Math.floor(i / cols)
      commCenters.set(c, {
        x: cellW * (col + 1) - width / 2,
        y: cellH * (row + 1) - height / 2,
      })
    })

    const linkForce = fg.d3Force('link') as d3.ForceLink<GraphNode, GraphEdge> | undefined
    if (linkForce) {
      linkForce
        .distance(d => {
          if (d.relation === 'shares_data_with') return 70
          if (d.relation === 'conceptually_related_to') return 120
          return 90
        })
        .strength(d => Math.min(0.25, (d.confidence_score || 0.3) * 0.25))
    }

    const chargeForce = fg.d3Force('charge') as d3.ForceManyBody<GraphNode> | undefined
    if (chargeForce) chargeForce.strength(-350).distanceMax(600).theta(0.9)

    fg.d3Force('center', d3.forceCenter(0, 0).strength(0.03))
    fg.d3Force(
      'collision',
      d3.forceCollide<GraphNode>()
        .radius(d => Math.max(3, Math.min(8, 2 + d.links * 0.8)) + 10)
        .strength(1)
        .iterations(2),
    )
    fg.d3Force('commX', d3.forceX<GraphNode>(d => commCenters.get(d.community)?.x || 0).strength(0.08))
    fg.d3Force('commY', d3.forceY<GraphNode>(d => commCenters.get(d.community)?.y || 0).strength(0.08))

    fg.d3ReheatSimulation()
  }, [enriched, dims])

  // Node canvas render with zoom-based labels
  const nodeCanvasObject = useCallback((node: GraphNode, ctx: CanvasRenderingContext2D, globalScale: number) => {
    const x = node.x ?? 0
    const y = node.y ?? 0
    const baseR = Math.max(3, Math.min(8, 2 + node.links * 0.8))

    const isHovered = hoveredId === node.id
    const isConnected = hoveredId ? adjacency.get(hoveredId)?.has(node.id) : false
    const dim = hoveredId && !isHovered && !isConnected

    const r = isHovered ? baseR + 3 : baseR
    const fill = getNodeColor(node)
    const alpha = dim ? 0.08 : 0.85

    ctx.beginPath()
    ctx.arc(x, y, r, 0, 2 * Math.PI)
    ctx.fillStyle = hexToRgba(fill, alpha)
    ctx.fill()
    ctx.strokeStyle = dim ? 'rgba(255,255,255,0.3)' : '#fff'
    ctx.lineWidth = 1.2 / globalScale
    ctx.stroke()

    const k = globalScale
    let labelOpacity = 0
    if (k > 1.5) labelOpacity = 0.9
    else if (k > 0.8) labelOpacity = 0.6
    else if (k > 0.4) labelOpacity = 0.3
    if (hoveredId) labelOpacity = isHovered || isConnected ? 1 : 0.04

    if (labelOpacity > 0.02) {
      let text: string
      if (k > 3) text = node.label
      else if (k > 1.5) text = node.label.length > 24 ? node.label.slice(0, 22) + '...' : node.label
      else if (k > 0.8) text = node.label.length > 14 ? node.label.slice(0, 12) + '...' : node.label
      else text = node.label.length > 8 ? node.label.slice(0, 6) + '...' : node.label

      const fontSize = Math.max(6, Math.min(13, 10 / Math.sqrt(k)))
      ctx.font = `${isHovered ? 700 : 500} ${fontSize}px Inter, sans-serif`
      ctx.fillStyle = hexToRgba('#475569', labelOpacity)
      ctx.textBaseline = 'middle'
      ctx.textAlign = 'left'
      ctx.fillText(text, x + r + 4, y)
    }
  }, [getNodeColor, hoveredId, adjacency])

  // Pointer area (keep hit target constant regardless of zoom)
  const nodePointerAreaPaint = useCallback((node: GraphNode, color: string, ctx: CanvasRenderingContext2D) => {
    const x = node.x ?? 0
    const y = node.y ?? 0
    const baseR = Math.max(3, Math.min(8, 2 + node.links * 0.8))
    ctx.beginPath()
    ctx.arc(x, y, baseR + 4, 0, 2 * Math.PI)
    ctx.fillStyle = color
    ctx.fill()
  }, [])

  // Edge styling
  const linkColor = useCallback((e: GraphEdge): string => {
    const style = getRelationStyle(e.relation)
    if (hoveredId) {
      const s = typeof e.source === 'string' ? e.source : e.source.id
      const t = typeof e.target === 'string' ? e.target : e.target.id
      const active = s === hoveredId || t === hoveredId
      return hexToRgba(style.color, active ? 0.8 : 0.02)
    }
    return hexToRgba(style.color, Math.max(0.1, e.confidence_score * 0.5))
  }, [hoveredId])

  const linkWidth = useCallback((e: GraphEdge): number => {
    const style = getRelationStyle(e.relation)
    if (hoveredId) {
      const s = typeof e.source === 'string' ? e.source : e.source.id
      const t = typeof e.target === 'string' ? e.target : e.target.id
      if (s === hoveredId || t === hoveredId) return 2.5
    }
    return style.width
  }, [hoveredId])

  const linkLineDash = useCallback((e: GraphEdge): number[] | null => {
    const dash = getRelationStyle(e.relation).dash
    return dash.length ? dash : null
  }, [])

  const handleNodeHover = useCallback((node: GraphNode | null) => {
    if (!node) {
      setHoveredId(null)
      setHoveredNode(null)
      return
    }
    setHoveredId(node.id)
    if (!enriched) return
    const connected: { id: string; relation: string }[] = []
    for (const e of enriched.edges) {
      const s = typeof e.source === 'string' ? e.source : e.source.id
      const t = typeof e.target === 'string' ? e.target : e.target.id
      if (s === node.id) connected.push({ id: t, relation: e.relation })
      if (t === node.id) connected.push({ id: s, relation: e.relation })
    }
    const commInfo = communityMap.get(node.community)
    setHoveredNode({
      label: node.label,
      community: commInfo?.label || `Community ${node.community}`,
      edges: connected.slice(0, 8).map(c => {
        const targetNode = enriched.nodes.find(n => n.id === c.id)
        return `${c.relation} → ${targetNode?.label || c.id.split('/').pop()}`
      }),
    })
  }, [enriched, communityMap])

  const handleEngineStop = useCallback(() => {
    const fg = fgRef.current
    if (!fg) return
    fg.zoomToFit(400, 40)
    // Freeze node positions so panning/zooming doesn't jitter the layout
    if (enriched) {
      for (const n of enriched.nodes) {
        n.fx = n.x
        n.fy = n.y
      }
    }
  }, [enriched])

  const handleZoom = useCallback((t: { k: number }) => {
    setZoomLevel(t.k)
  }, [])

  if (error) return (
    <div style={{ padding: 40, textAlign: 'center', color: '#64748b' }}>
      <div style={{ fontSize: 14, fontWeight: 500 }}>Failed to load graph</div>
      <div style={{ fontSize: 13, marginTop: 4, color: '#94a3b8' }}>{error}</div>
    </div>
  )

  if (!data) return (
    <div style={{
      display: 'flex', alignItems: 'center', justifyContent: 'center',
      height: '100%', gap: 10, color: '#94a3b8', fontSize: 13,
    }}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" style={{ animation: 'spin 1s linear infinite' }}>
        <path d="M21 12a9 9 0 1 1-6.219-8.56"/>
      </svg>
      Loading graph...
    </div>
  )

  if (data.nodes.length === 0) return (
    <div style={{ padding: 40, textAlign: 'center', color: '#94a3b8', fontSize: 13 }}>No files in scope</div>
  )

  const edgeTypes = Array.from(new Set(data.edges.map(e => e.relation))).filter(Boolean)
  const communityList = data.communities || []

  return (
    <div ref={containerRef} style={{
      width: '100%', height: '100%', position: 'relative',
      borderRadius: 16, overflow: 'hidden', background: '#fafbfc',
    }}>
      {/* Top bar */}
      <div style={{
        position: 'absolute', top: 14, left: 14, zIndex: 10,
        display: 'flex', gap: 8, alignItems: 'center',
      }}>
        <div style={{
          background: 'rgba(255,255,255,0.92)', backdropFilter: 'blur(12px)',
          borderRadius: 10, padding: '8px 14px', border: '1px solid #f1f5f9',
          boxShadow: '0 1px 4px rgba(0,0,0,0.03)',
          display: 'flex', gap: 14, fontSize: 11, color: '#64748b',
        }}>
          <span><strong style={{ color: '#0f172a' }}>{data.nodes.length}</strong> files</span>
          <span><strong style={{ color: '#0f172a' }}>{data.edges.length}</strong> links</span>
          <span><strong style={{ color: '#0f172a' }}>{communityList.length}</strong> clusters</span>
          <span><strong style={{ color: '#0f172a' }}>{Math.round(zoomLevel * 100)}%</strong></span>
        </div>

        <div style={{
          background: 'rgba(255,255,255,0.92)', backdropFilter: 'blur(12px)',
          borderRadius: 10, padding: '4px', border: '1px solid #f1f5f9',
          boxShadow: '0 1px 4px rgba(0,0,0,0.03)',
          display: 'flex', gap: 2, fontSize: 11,
        }}>
          {(['community', 'folder'] as const).map(mode => (
            <button
              key={mode}
              onClick={() => setColorBy(mode)}
              style={{
                padding: '4px 10px',
                borderRadius: 7,
                border: 'none',
                fontSize: 11,
                fontWeight: 500,
                cursor: 'pointer',
                background: colorBy === mode ? '#6366f1' : 'transparent',
                color: colorBy === mode ? '#fff' : '#64748b',
                transition: 'all 0.15s',
              }}
            >
              {mode === 'community' ? 'Clusters' : 'Folders'}
            </button>
          ))}
        </div>
      </div>

      {hoveredNode && (
        <div style={{
          position: 'absolute', top: 14, right: 14, zIndex: 11,
          background: 'rgba(255,255,255,0.95)', backdropFilter: 'blur(12px)',
          borderRadius: 12, padding: '12px 16px', border: '1px solid #e0e7ff',
          boxShadow: '0 2px 12px rgba(99,102,241,0.1)',
          maxWidth: 320, minWidth: 180,
        }}>
          <div style={{ fontSize: 14, fontWeight: 600, color: '#0f172a', marginBottom: 4 }}>
            {hoveredNode.label}
          </div>
          <div style={{ fontSize: 11, color: '#6366f1', fontWeight: 500, marginBottom: 6 }}>
            {hoveredNode.community}
          </div>
          {hoveredNode.edges.length > 0 && (
            <div style={{ borderTop: '1px solid #f1f5f9', paddingTop: 6 }}>
              {hoveredNode.edges.map((e, i) => (
                <div key={i} style={{ fontSize: 10, color: '#64748b', marginBottom: 2 }}>
                  {e}
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      <div style={{
        position: 'absolute', bottom: 14, left: 14, zIndex: 10,
        background: 'rgba(255,255,255,0.92)', backdropFilter: 'blur(12px)',
        borderRadius: 12, padding: '10px 14px', border: '1px solid #f1f5f9',
        boxShadow: '0 1px 4px rgba(0,0,0,0.03)',
        maxWidth: 440, maxHeight: 200, overflowY: 'auto',
      }}>
        {colorBy === 'community' && communityList.length > 0 && (
          <div>
            <div style={{ fontSize: 9, fontWeight: 600, color: '#94a3b8', textTransform: 'uppercase', letterSpacing: '0.1em', marginBottom: 6 }}>
              Clusters
            </div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: '3px 12px', marginBottom: edgeTypes.length ? 8 : 0 }}>
              {communityList.slice(0, 16).map(c => (
                <span key={c.id} style={{ display: 'flex', alignItems: 'center', gap: 4, fontSize: 10, color: '#475569', fontWeight: 500 }}>
                  <span style={{ width: 7, height: 7, borderRadius: '50%', backgroundColor: communityColors.get(c.id) || '#94a3b8', flexShrink: 0 }} />
                  {c.label}
                  <span style={{ color: '#cbd5e1', fontSize: 9 }}>{c.nodes.length}</span>
                </span>
              ))}
            </div>
          </div>
        )}

        {edgeTypes.length > 0 && (
          <div>
            <div style={{ fontSize: 9, fontWeight: 600, color: '#94a3b8', textTransform: 'uppercase', letterSpacing: '0.1em', marginBottom: 6 }}>
              Relationships
            </div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: '3px 12px' }}>
              {edgeTypes.map(t => {
                const style = getRelationStyle(t)
                const count = data.edges.filter(e => e.relation === t).length
                return (
                  <span key={t} style={{ display: 'flex', alignItems: 'center', gap: 5, fontSize: 10, color: '#475569', fontWeight: 500 }}>
                    <svg width="14" height="6" style={{ flexShrink: 0 }}>
                      <line x1="0" y1="3" x2="14" y2="3" stroke={style.color} strokeWidth={Math.max(1.5, style.width)} strokeDasharray={style.dash.join(',')} />
                    </svg>
                    {t.replace(/_/g, ' ')}
                    <span style={{ color: '#cbd5e1', fontSize: 9 }}>{count}</span>
                  </span>
                )
              })}
            </div>
          </div>
        )}
      </div>

      {!hoveredNode && (
        <div style={{
          position: 'absolute', top: 14, right: 14, zIndex: 10,
          background: 'rgba(255,255,255,0.92)', backdropFilter: 'blur(12px)',
          borderRadius: 10, padding: '8px 14px', border: '1px solid #f1f5f9',
          boxShadow: '0 1px 4px rgba(0,0,0,0.03)',
          fontSize: 11, color: '#94a3b8',
        }}>
          Scroll to zoom · Labels expand as you zoom in
        </div>
      )}

      {enriched && dims && (
        <ForceGraph2D<GraphNode, GraphEdge>
          ref={fgRef}
          graphData={{ nodes: enriched.nodes, links: enriched.edges }}
          width={dims.w}
          height={dims.h}
          backgroundColor="#fafbfc"
          nodeId="id"
          nodeRelSize={1}
          nodeCanvasObject={nodeCanvasObject}
          nodePointerAreaPaint={nodePointerAreaPaint}
          linkColor={linkColor}
          linkWidth={linkWidth}
          linkLineDash={linkLineDash}
          onNodeHover={handleNodeHover}
          onNodeClick={(n) => onSelectFile(n.id)}
          onEngineStop={handleEngineStop}
          onZoom={handleZoom}
          cooldownTicks={100}
          warmupTicks={200}
          d3VelocityDecay={0.8}
          d3AlphaDecay={0.05}
          d3AlphaMin={0.02}
          enableNodeDrag={false}
          onNodeDragEnd={undefined}
          minZoom={0.05}
          maxZoom={8}
        />
      )}
    </div>
  )
}
