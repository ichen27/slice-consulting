/** Stacked documents form an open, connected knowledge layer. */
export function EKBMark({ size = 44, rounded = false }: { size?: number; rounded?: boolean }) {
  return (
    <svg
      viewBox="0 0 48 48"
      width={size}
      height={size}
      aria-hidden="true"
      style={{ flexShrink: 0, borderRadius: rounded ? 10 : 0 }}
    >
      <rect width="48" height="48" rx="11" fill="#177b70" />
      <path
        d="M12 16 24 10l12 6-12 6-12-6Zm0 8 12 6 12-6M12 32l12 6 12-6"
        fill="none"
        stroke="#d2f3e8"
        strokeWidth="2.5"
        strokeLinejoin="round"
      />
      <path d="m12 16 12 6 12-6" fill="none" stroke="#fff" strokeWidth="2.5" />
    </svg>
  )
}
export function EKBWordmark({ compact = false }: { compact?: boolean }) {
  return (
    <div style={{ color: '#172b35', lineHeight: 1.2 }}>
      <strong style={{ fontSize: compact ? 20 : 26, letterSpacing: '-.8px' }}>EKB</strong>
      <div
        style={{
          fontSize: compact ? 8 : 10,
          letterSpacing: '.05em',
          color: '#71818a',
          marginTop: 3,
        }}
      >
        ENTERPRISE KNOWLEDGE BASE
      </div>
    </div>
  )
}
