import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, expect, it, vi } from 'vitest'
import { DashboardHome } from './DashboardHome'
vi.mock('./api', () => ({
  listSpaces: async () => [{ ID: 'engineering', Name: 'Engineering', Role: 'owner' }],
  createSpace: vi.fn(),
}))
vi.mock('../auth/AuthProvider', () => ({
  useAuth: () => ({ user: { name: 'Developer', email: 'dev@localhost' }, logout: vi.fn() }),
}))
vi.mock('../api/client', () => ({
  searchFiles: async () => [
    {
      path: 'spaces/engineering/notes/runbooks/rollback.md',
      snippet: 'Roll back to the previous release.',
      line: 4,
      score: 2.1,
    },
  ],
  readFile: async () => ({ content: '# Rollback', etag: '1' }),
}))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })
const container = document.createElement('div')
document.body.append(container)
let root: ReturnType<typeof createRoot>
afterEach(() => {
  act(() => root.unmount())
  container.innerHTML = ''
})
it('lets a developer search the knowledge base and open the matching source', async () => {
  root = createRoot(container)
  await act(async () =>
    root.render(
      <MemoryRouter future={{ v7_startTransition: true, v7_relativeSplatPath: true }}>
        <DashboardHome />
      </MemoryRouter>,
    ),
  )
  expect(container.textContent).toContain('Enterprise Knowledge Base System')
  const input = container.querySelector<HTMLInputElement>('input[type="search"]')!
  expect(input).not.toBeNull()
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(
      input,
      'rollback',
    )
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
  await act(async () =>
    container
      .querySelector('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })),
  )
  expect(container.textContent).toContain('Roll back to the previous release.')
  const source = Array.from(container.querySelectorAll('button')).find((b) =>
    b.textContent?.includes('rollback.md'),
  )!
  await act(async () => source.click())
  expect(container.querySelector('[role="dialog"]')?.textContent).toContain('# Rollback')
})
