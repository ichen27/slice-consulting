import { useEffect, useRef, useState } from 'react'
import * as d3 from 'd3'

interface GraphNode extends d3.SimulationNodeDatum {
  id: string
  label: string
  group: string
  links: number
}

interface GraphEdge {
  source: string | GraphNode
  target: string | GraphNode
}

interface GraphData {
  nodes: GraphNode[]
  edges: GraphEdge[]
}

interface GraphViewProps {
  scope: string
  onSelectFile: (path: string) => void
}

const GROUP_COLORS: Record<string, string> = {
  concepts: '#4285f4',
  summaries: '#34a853',
  connections: '#fbbc04',
  raw: '#ea4335',
  output: '#9c27b0',
  articles: '#ff6d00',
  papers: '#00bcd4',
  queries: '#795548',
  reports: '#607d8b',
}

export function GraphView({ scope, onSelectFile }: GraphViewProps) {
  const svgRef = useRef<SVGSVGElement>(null)
  const [data, setData] = useState<GraphData | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    fetch(`/api/graph?scope=${encodeURIComponent(scope)}`, {
      headers: {
        'Authorization': `Bearer ${localStorage.getItem('access_token') || ''}`,
      },
    })
      .then(r => r.json())
      .then(d => setData(d))
      .catch(e => setError(e.message))
  }, [scope])

  useEffect(() => {
    if (!data || !svgRef.current) return

    const svg = d3.select(svgRef.current)
    svg.selectAll('*').remove()

    const width = svgRef.current.clientWidth || 800
    const height = svgRef.current.clientHeight || 600

    // Zoom
    const g = svg.append('g')
    svg.call(
      d3.zoom<SVGSVGElement, unknown>()
        .scaleExtent([0.1, 4])
        .on('zoom', (event) => g.attr('transform', event.transform))
    )

    const simulation = d3.forceSimulation<GraphNode>(data.nodes)
      .force('link', d3.forceLink<GraphNode, GraphEdge>(data.edges)
        .id(d => d.id)
        .distance(100))
      .force('charge', d3.forceManyBody().strength(-200))
      .force('center', d3.forceCenter(width / 2, height / 2))
      .force('collision', d3.forceCollide().radius(30))

    // Edges
    const link = g.append('g')
      .selectAll('line')
      .data(data.edges)
      .join('line')
      .attr('stroke', '#ddd')
      .attr('stroke-width', 1.5)

    // Nodes
    const node = g.append('g')
      .selectAll<SVGCircleElement, GraphNode>('circle')
      .data(data.nodes)
      .join('circle')
      .attr('r', d => Math.max(6, Math.min(20, 4 + d.links * 3)))
      .attr('fill', d => GROUP_COLORS[d.group] || '#999')
      .attr('stroke', '#fff')
      .attr('stroke-width', 1.5)
      .style('cursor', 'pointer')
      .on('click', (_, d) => onSelectFile(d.id))
      .call(d3.drag<SVGCircleElement, GraphNode>()
        .on('start', (event, d) => {
          if (!event.active) simulation.alphaTarget(0.3).restart()
          d.fx = d.x
          d.fy = d.y
        })
        .on('drag', (event, d) => {
          d.fx = event.x
          d.fy = event.y
        })
        .on('end', (event, d) => {
          if (!event.active) simulation.alphaTarget(0)
          d.fx = null
          d.fy = null
        }))

    // Labels
    const label = g.append('g')
      .selectAll('text')
      .data(data.nodes)
      .join('text')
      .text(d => d.label)
      .attr('font-size', 11)
      .attr('dx', 14)
      .attr('dy', 4)
      .attr('fill', '#555')
      .style('pointer-events', 'none')

    // Hover highlight
    node
      .on('mouseenter', (_event, d) => {
        const connected = new Set<string>()
        data.edges.forEach(e => {
          const src = typeof e.source === 'string' ? e.source : e.source.id
          const tgt = typeof e.target === 'string' ? e.target : e.target.id
          if (src === d.id) connected.add(tgt)
          if (tgt === d.id) connected.add(src)
        })
        node.attr('opacity', n => n.id === d.id || connected.has(n.id) ? 1 : 0.15)
        link.attr('opacity', e => {
          const src = typeof e.source === 'string' ? e.source : (e.source as GraphNode).id
          const tgt = typeof e.target === 'string' ? e.target : (e.target as GraphNode).id
          return src === d.id || tgt === d.id ? 1 : 0.05
        })
        label.attr('opacity', n => n.id === d.id || connected.has(n.id) ? 1 : 0.15)
      })
      .on('mouseleave', () => {
        node.attr('opacity', 1)
        link.attr('opacity', 1)
        label.attr('opacity', 1)
      })

    simulation.on('tick', () => {
      link
        .attr('x1', d => (d.source as GraphNode).x!)
        .attr('y1', d => (d.source as GraphNode).y!)
        .attr('x2', d => (d.target as GraphNode).x!)
        .attr('y2', d => (d.target as GraphNode).y!)
      node
        .attr('cx', d => d.x!)
        .attr('cy', d => d.y!)
      label
        .attr('x', d => d.x!)
        .attr('y', d => d.y!)
    })

    return () => { simulation.stop() }
  }, [data, onSelectFile])

  if (error) return <div style={{ padding: 24, color: '#888' }}>Failed to load graph: {error}</div>
  if (!data) return <div style={{ padding: 24, color: '#888' }}>Loading graph...</div>
  if (data.nodes.length === 0) return <div style={{ padding: 24, color: '#888' }}>No files in scope</div>

  return (
    <div style={{ width: '100%', height: '100%', position: 'relative' }}>
      <div style={{
        position: 'absolute',
        top: 8,
        right: 8,
        display: 'flex',
        gap: 8,
        flexWrap: 'wrap',
        fontSize: 11,
        color: '#888',
      }}>
        {Object.entries(GROUP_COLORS).map(([group, color]) => (
          <span key={group} style={{ display: 'flex', alignItems: 'center', gap: 3 }}>
            <span style={{ width: 8, height: 8, borderRadius: '50%', backgroundColor: color, display: 'inline-block' }} />
            {group}
          </span>
        ))}
      </div>
      <svg ref={svgRef} style={{ width: '100%', height: '100%' }} />
    </div>
  )
}
