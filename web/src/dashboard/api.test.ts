import { expect, it, vi, afterEach } from 'vitest'
import { createSpace } from './api'
import { apiFetch } from '../api/client'
vi.mock('../api/client', () => ({ apiFetch: vi.fn() }))
afterEach(() => vi.resetAllMocks())
it('normalizes the create response so navigation uses the returned space id', async () => {
  vi.mocked(apiFetch).mockResolvedValue(
    new Response(
      JSON.stringify({ id: 'platform', slug: 'platform', name: 'Platform', kind: 'shared' }),
      { status: 201 },
    ),
  )
  const space = await createSpace('Platform')
  expect(space.ID).toBe('platform')
  expect(space.Name).toBe('Platform')
  expect(space.Role).toBe('owner')
})
