/**
 * Slice Consulting mark — a citrus slice with 10 wedges.
 * Recreated from the brand HTML (Downloads/Slice Consulting Logo.html).
 */
export function SliceMark({ size = 44, rounded = false }: { size?: number; rounded?: boolean }) {
  const wedges = Array.from({ length: 10 }, (_, i) => (
    <rect key={i} x={-2.2} y={-74} width={4.4} height={74} rx={2.2} transform={`rotate(${i * 36})`} />
  ))
  const svg = (
    <svg viewBox="0 0 200 200" width={size} height={size}>
      <circle cx={100} cy={100} r={94} fill="#E07A1F" />
      <circle cx={100} cy={100} r={82} fill="#FFFFFF" />
      <circle cx={100} cy={100} r={74} fill="#F29A2E" />
      <g transform="translate(100 100)" fill="#FFFFFF">{wedges}</g>
      <circle cx={100} cy={100} r={9} fill="#FFFFFF" />
      <circle cx={100} cy={100} r={5.5} fill="#F29A2E" />
    </svg>
  )
  if (!rounded) return svg
  return (
    <div style={{
      width: size, height: size, borderRadius: size * 0.22,
      background: '#0B0B0B', display: 'flex', alignItems: 'center', justifyContent: 'center',
    }}>
      <svg viewBox="0 0 200 200" width={size * 0.75} height={size * 0.75}>
        <circle cx={100} cy={100} r={94} fill="#E07A1F" />
        <circle cx={100} cy={100} r={82} fill="#FFFFFF" />
        <circle cx={100} cy={100} r={74} fill="#F29A2E" />
        <g transform="translate(100 100)" fill="#FFFFFF">{wedges}</g>
        <circle cx={100} cy={100} r={9} fill="#FFFFFF" />
        <circle cx={100} cy={100} r={5.5} fill="#F29A2E" />
      </svg>
    </div>
  )
}

export function SliceWordmark({ compact = false }: { compact?: boolean }) {
  return (
    <div style={{
      display: 'flex',
      flexDirection: 'column',
      lineHeight: 1,
      letterSpacing: '0.04em',
      color: '#0B0B0B',
      fontWeight: 800,
      fontFamily: '"Helvetica Neue", Helvetica, Arial, sans-serif',
    }}>
      <span style={{ fontSize: compact ? 15 : 22 }}>SLICE</span>
      <span style={{ fontSize: compact ? 15 : 22, marginTop: 2 }}>CONSULTING</span>
      <span style={{
        fontSize: compact ? 7 : 9,
        letterSpacing: '0.22em',
        color: '#6B6B6B',
        fontWeight: 600,
        marginTop: 4,
      }}>SYRACUSE UNIVERSITY</span>
    </div>
  )
}

export const BRAND = {
  orange: '#F29A2E',
  orangeDeep: '#E07A1F',
  ink: '#0B0B0B',
  paper: '#FFFFFF',
  muted: '#6B6B6B',
  cream: '#F6F4EF',
  creamEdge: '#ECE7DB',
} as const
