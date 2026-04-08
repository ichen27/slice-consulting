import { useEffect, useRef, useState, useMemo } from 'react'
import * as d3 from 'd3'
import { apiFetch } from '../api/client'

interface GraphNode extends d3.SimulationNodeDatum {
  id: string
  label: string
  group: string
  links: number
  community: number
  file_type?: string
  folder: string
  topGroup: string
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

const RELATION_STYLES: Record<string, { color: string; dash: string; width: number }> = {
  references: { color: '#6366f1', dash: '', width: 1.5 },
  conceptually_related_to: { color: '#f59e0b', dash: '4,3', width: 1 },
  shares_data_with: { color: '#94a3b8', dash: '2,2', width: 0.6 },
  calls: { color: '#ef4444', dash: '', width: 1.5 },
  implements: { color: '#22c55e', dash: '', width: 1.5 },
  cites: { color: '#8b5cf6', dash: '6,3', width: 1.2 },
  semantically_similar_to: { color: '#f97316', dash: '4,3', width: 1 },
}

function getRelationStyle(relation: string) {
  return RELATION_STYLES[relation] || { color: '#cbd5e1', dash: '', width: 0.8 }
}

export function GraphView({ scope, onSelectFile }: GraphViewProps) {
  const svgRef = useRef<SVGSVGElement>(null)
  const [data, setData] = useState<GraphData | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [hoveredNode, setHoveredNode] = useState<{ label: string; community: string; edges: string[] } | null>(null)
  const [zoomLevel, setZoomLevel] = useState(1)
  const [colorBy, setColorBy] = useState<'community' | 'folder'>('community')

  useEffect(() => {
    apiFetch(`/api/graph?scope=${encodeURIComponent(scope)}`)
      .then(r => r.json())
      .then(d => setData(d))
      .catch(e => setError(e.message))
  }, [scope])

  // Community color map
  const communityColors = useMemo(() => {
    if (!data) return new Map<number, string>()
    const map = new Map<number, string>()
    const ids = Array.from(new Set(data.nodes.map(n => n.community))).sort()
    ids.forEach((id, i) => map.set(id, PALETTE[i % PALETTE.length]))
    return map
  }, [data])

  // Folder color map
  const folderColors = useMemo(() => {
    if (!data) return new Map<string, string>()
    const map = new Map<string, string>()
    const folders = Array.from(new Set(data.nodes.map(n => {
      let rel = n.id
      if (rel.startsWith(scope + '/')) rel = rel.slice(scope.length + 1)
      return rel.split('/').slice(0, -1).join('/')
    }))).sort()
    folders.forEach((f, i) => map.set(f, PALETTE[i % PALETTE.length]))
    return map
  }, [data, scope])

  function getNodeColor(node: GraphNode): string {
    if (colorBy === 'community') {
      return communityColors.get(node.community) || '#94a3b8'
    }
    return folderColors.get(node.folder) || '#94a3b8'
  }

  useEffect(() => {
    if (!data || !svgRef.current) return

    const svg = d3.select(svgRef.current)
    svg.selectAll('*').remove()

    const container = svgRef.current.parentElement!
    const width = container.clientWidth || 900
    const height = container.clientHeight || 650
    svg.attr('width', width).attr('height', height)

    const communityMap = new Map<number, CommunityInfo>()
    for (const c of (data.communities || [])) {
      communityMap.set(c.id, c)
    }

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

    // Spread communities in a grid-like arrangement
    const comms = Array.from(new Set(nodes.map(n => n.community)))
    const commCenters = new Map<number, { x: number; y: number }>()
    const cols = Math.ceil(Math.sqrt(comms.length))
    const cellW = width / (cols + 1)
    const cellH = height / (Math.ceil(comms.length / cols) + 1)
    comms.forEach((c, i) => {
      const col = i % cols
      const row = Math.floor(i / cols)
      commCenters.set(c, {
        x: cellW * (col + 1),
        y: cellH * (row + 1),
      })
    })

    // Run simulation to completion
    const simulation = d3.forceSimulation<GraphNode>(nodes)
      .force('link', d3.forceLink<GraphNode, GraphEdge>(edges)
        .id(d => d.id)
        .distance(d => {
          if (d.relation === 'shares_data_with') return 30
          if (d.relation === 'conceptually_related_to') return 60
          return 50
        })
        .strength(d => Math.min(0.3, (d.confidence_score || 0.3) * 0.3)))
      .force('charge', d3.forceManyBody().strength(-80).distanceMax(300))
      .force('center', d3.forceCenter(width / 2, height / 2).strength(0.02))
      .force('collision', d3.forceCollide().radius(18).strength(0.8))
      .force('commX', d3.forceX<GraphNode>(d => commCenters.get(d.community)?.x || width / 2).strength(0.25))
      .force('commY', d3.forceY<GraphNode>(d => commCenters.get(d.community)?.y || height / 2).strength(0.25))
      .stop()

    for (let i = 0; i < 500; i++) simulation.tick()

    // Zoom
    const g = svg.append('g')
    const zoomBehavior = d3.zoom<SVGSVGElement, unknown>()
      .scaleExtent([0.1, 8])
      .on('zoom', (event) => {
        g.attr('transform', event.transform)
        const k = event.transform.k as number
        setZoomLevel(k)

        // Labels appear as you zoom in
        const labelSize = Math.max(6, Math.min(13, 10 / Math.sqrt(k)))
        g.selectAll<SVGTextElement, GraphNode>('.node-label')
          .attr('font-size', labelSize)
          .attr('opacity', () => {
            if (k > 1.5) return 0.9
            if (k > 0.8) return 0.6
            if (k > 0.4) return 0.3
            return 0
          })
          .text((d: GraphNode) => {
            if (k > 3) return d.label
            if (k > 1.5) return d.label.length > 24 ? d.label.slice(0, 22) + '...' : d.label
            if (k > 0.8) return d.label.length > 14 ? d.label.slice(0, 12) + '...' : d.label
            return d.label.length > 8 ? d.label.slice(0, 6) + '...' : d.label
          })

        // Scale edges
        g.selectAll<SVGLineElement, GraphEdge>('.edge-line')
          .attr('stroke-width', (d: GraphEdge) => {
            const style = getRelationStyle(d.relation)
            return style.width / Math.pow(k, 0.35)
          })
      })
    svg.call(zoomBehavior)

    // Auto-fit — zoom out enough to see all clusters
    const xs = nodes.map(n => n.x!)
    const ys = nodes.map(n => n.y!)
    const graphWidth = Math.max(...xs) - Math.min(...xs) + 100
    const graphHeight = Math.max(...ys) - Math.min(...ys) + 100
    const graphCx = (Math.max(...xs) + Math.min(...xs)) / 2
    const graphCy = (Math.max(...ys) + Math.min(...ys)) / 2
    const fitScale = Math.min(width / graphWidth, height / graphHeight) * 0.9
    svg.call(zoomBehavior.transform, d3.zoomIdentity
      .translate(width / 2, height / 2)
      .scale(Math.max(0.05, Math.min(1, fitScale)))
      .translate(-graphCx, -graphCy))

    // Draw community hulls (convex hull around community nodes)
    const commGroups = new Map<number, GraphNode[]>()
    for (const n of nodes) {
      if (!commGroups.has(n.community)) commGroups.set(n.community, [])
      commGroups.get(n.community)!.push(n)
    }

    for (const [commId, commNodes] of commGroups) {
      if (commNodes.length < 3) continue
      const points: [number, number][] = commNodes.map(n => [n.x!, n.y!])
      const hull = d3.polygonHull(points)
      if (!hull) continue

      const color = communityColors.get(commId) || '#94a3b8'

      // Expand hull slightly
      const centroid = d3.polygonCentroid(hull)
      const expanded = hull.map(p => {
        const dx = p[0] - centroid[0]
        const dy = p[1] - centroid[1]
        const len = Math.sqrt(dx * dx + dy * dy)
        const expand = 20
        return [p[0] + (dx / len) * expand, p[1] + (dy / len) * expand] as [number, number]
      })

      g.append('path')
        .attr('class', 'community-hull')
        .attr('d', `M${expanded.map(p => p.join(',')).join('L')}Z`)
        .attr('fill', color)
        .attr('fill-opacity', 0.04)
        .attr('stroke', color)
        .attr('stroke-opacity', 0.15)
        .attr('stroke-width', 1)
        .attr('stroke-dasharray', '6,4')

      // Community label
      const info = communityMap.get(commId)
      if (info) {
        g.append('text')
          .attr('class', 'community-label')
          .attr('x', centroid[0])
          .attr('y', centroid[1] - Math.max(...commNodes.map(n => Math.abs(n.y! - centroid[1]))) - 12)
          .attr('text-anchor', 'middle')
          .attr('font-size', 11)
          .attr('font-weight', 700)
          .attr('font-family', 'Inter, sans-serif')
          .attr('fill', color)
          .attr('fill-opacity', 0.5)
          .attr('letter-spacing', '0.03em')
          .text(info.label)
      }
    }

    // Edges
    const link = g.append('g')
      .selectAll<SVGLineElement, GraphEdge>('line')
      .data(edges)
      .join('line')
      .attr('class', 'edge-line')
      .attr('x1', d => (d.source as GraphNode).x!)
      .attr('y1', d => (d.source as GraphNode).y!)
      .attr('x2', d => (d.target as GraphNode).x!)
      .attr('y2', d => (d.target as GraphNode).y!)
      .attr('stroke', d => getRelationStyle(d.relation).color)
      .attr('stroke-width', d => getRelationStyle(d.relation).width)
      .attr('stroke-opacity', d => Math.max(0.1, d.confidence_score * 0.5))
      .attr('stroke-dasharray', d => getRelationStyle(d.relation).dash)

    // Nodes
    const node = g.append('g')
      .selectAll<SVGCircleElement, GraphNode>('circle')
      .data(nodes)
      .join('circle')
      .attr('class', 'node-circle')
      .attr('cx', d => d.x!)
      .attr('cy', d => d.y!)
      .attr('r', d => Math.max(4, Math.min(12, 3 + d.links * 1.5)))
      .attr('fill', d => getNodeColor(d))
      .attr('fill-opacity', 0.85)
      .attr('stroke', '#fff')
      .attr('stroke-width', 1.2)
      .style('cursor', 'pointer')
      .on('click', (_, d) => onSelectFile(d.id))

    // Labels — hidden at default zoom, appear as you zoom in
    const label = g.append('g')
      .selectAll<SVGTextElement, GraphNode>('text')
      .data(nodes)
      .join('text')
      .attr('class', 'node-label')
      .attr('x', d => d.x!)
      .attr('y', d => d.y!)
      .attr('dx', d => Math.max(3, Math.min(10, 3 + d.links * 1.2)) + 4)
      .attr('dy', 3.5)
      .attr('font-size', 9)
      .attr('font-family', 'Inter, sans-serif')
      .attr('font-weight', 500)
      .attr('fill', '#475569')
      .attr('opacity', 0)
      .style('pointer-events', 'none')
      .text(d => d.label.length > 8 ? d.label.slice(0, 6) + '...' : d.label)

    // Hover
    node
      .on('mouseenter', function (_, d) {
        const connected: { id: string; relation: string }[] = []
        edges.forEach(e => {
          const src = (e.source as GraphNode).id
          const tgt = (e.target as GraphNode).id
          if (src === d.id) connected.push({ id: tgt, relation: e.relation })
          if (tgt === d.id) connected.push({ id: src, relation: e.relation })
        })
        const connIds = new Set(connected.map(c => c.id))

        const commInfo = communityMap.get(d.community)
        setHoveredNode({
          label: d.label,
          community: commInfo?.label || `Community ${d.community}`,
          edges: connected.slice(0, 8).map(c => {
            const targetNode = nodes.find(n => n.id === c.id)
            return `${c.relation} → ${targetNode?.label || c.id.split('/').pop()}`
          }),
        })

        node.transition().duration(100)
          .attr('fill-opacity', n => n.id === d.id || connIds.has(n.id) ? 1 : 0.08)
          .attr('r', n => {
            const base = Math.max(4, Math.min(12, 3 + n.links * 1.5))
            return n.id === d.id ? base + 3 : base
          })

        link.transition().duration(100)
          .attr('stroke-opacity', e => {
            const src = (e.source as GraphNode).id
            const tgt = (e.target as GraphNode).id
            return src === d.id || tgt === d.id ? 0.8 : 0.02
          })
          .attr('stroke-width', e => {
            const src = (e.source as GraphNode).id
            const tgt = (e.target as GraphNode).id
            return (src === d.id || tgt === d.id) ? 2.5 : getRelationStyle(e.relation).width
          })

        label.transition().duration(100)
          .attr('opacity', n => n.id === d.id || connIds.has(n.id) ? 1 : 0.04)
          .attr('font-weight', n => n.id === d.id ? 700 : 500)
      })
      .on('mouseleave', function () {
        setHoveredNode(null)
        node.transition().duration(200)
          .attr('fill-opacity', 0.85)
          .attr('r', d => Math.max(4, Math.min(12, 3 + d.links * 1.5)))
        link.transition().duration(200)
          .attr('stroke-opacity', d => Math.max(0.1, d.confidence_score * 0.5))
          .attr('stroke-width', d => getRelationStyle(d.relation).width)
        label.transition().duration(200)
          .attr('opacity', 0.85)
          .attr('font-weight', 500)
      })

    return () => {}
  }, [data, scope, communityColors, folderColors, colorBy])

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
    <div style={{
      width: '100%', height: '100%', position: 'relative',
      borderRadius: 16, overflow: 'hidden', background: '#fafbfc',
    }}>
      {/* Top bar */}
      <div style={{
        position: 'absolute', top: 14, left: 14, zIndex: 10,
        display: 'flex', gap: 8, alignItems: 'center',
      }}>
        {/* Stats */}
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

        {/* Color toggle */}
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

      {/* Hovered info */}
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

      {/* Legend */}
      <div style={{
        position: 'absolute', bottom: 14, left: 14, zIndex: 10,
        background: 'rgba(255,255,255,0.92)', backdropFilter: 'blur(12px)',
        borderRadius: 12, padding: '10px 14px', border: '1px solid #f1f5f9',
        boxShadow: '0 1px 4px rgba(0,0,0,0.03)',
        maxWidth: 440, maxHeight: 200, overflowY: 'auto',
      }}>
        {/* Communities */}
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

        {/* Edge types */}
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
                      <line x1="0" y1="3" x2="14" y2="3" stroke={style.color} strokeWidth={Math.max(1.5, style.width)} strokeDasharray={style.dash} />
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

      {/* Zoom hint */}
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

      <svg ref={svgRef} style={{ width: '100%', height: '100%' }} />
    </div>
  )
}
