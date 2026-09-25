import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { afterEach, expect, it, vi } from 'vitest'
import { LoginPage } from './LoginPage'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })
const container = document.createElement('div')
let root: ReturnType<typeof createRoot>
afterEach(() => {
  act(() => root.unmount())
  vi.unstubAllGlobals()
})

it('shows local demo login and hides unconfigured OAuth providers', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(
      async () => new Response(JSON.stringify({ google: false, github: false, development: true })),
    ),
  )
  root = createRoot(container)
  await act(async () => root.render(<LoginPage />))
  expect(container.textContent).toContain('Local demo login')
  expect(container.textContent).not.toContain('Continue with Google')
  expect(container.textContent).not.toContain('Continue with GitHub')
})
it('explains setup when no authentication provider is configured', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(
      async () =>
        new Response(JSON.stringify({ google: false, github: false, development: false })),
    ),
  )
  root = createRoot(container)
  await act(async () => root.render(<LoginPage />))
  expect(container.textContent).toContain('No sign-in method is configured')
  expect(container.querySelectorAll('a')).toHaveLength(0)
})
