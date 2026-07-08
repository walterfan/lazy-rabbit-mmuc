import { describe, it, expect, vi } from 'vitest'
import { useAuth } from '../src/composables/useAuth'

function jsonResponse(status: number, body: unknown): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  } as Response
}

describe('useAuth', () => {
  it('login stores the token and sets logged-in state', async () => {
    const fetchFn = vi.fn(async () => jsonResponse(200, { token: 'jwt-123' }))
    const auth = useAuth(fetchFn as unknown as typeof fetch)
    const ok = await auth.login('alice', 'secret1')
    expect(ok).toBe(true)
    expect(auth.token.value).toBe('jwt-123')
    expect(auth.loggedIn.value).toBe(true)
    expect(auth.username.value).toBe('alice')
  })

  it('surfaces login error and stays logged out', async () => {
    const fetchFn = vi.fn(async () => jsonResponse(401, { error: 'invalid credentials' }))
    const auth = useAuth(fetchFn as unknown as typeof fetch)
    const ok = await auth.login('alice', 'wrong')
    expect(ok).toBe(false)
    expect(auth.loggedIn.value).toBe(false)
    expect(auth.errorMessage.value).toContain('invalid credentials')
  })

  it('signup then login obtains a token', async () => {
    const fetchFn = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse(201, { ok: true }))
      .mockResolvedValueOnce(jsonResponse(200, { token: 'jwt-xyz' }))
    const auth = useAuth(fetchFn as unknown as typeof fetch)
    expect(await auth.signup('bob', 'secret1')).toBe(true)
    expect(await auth.login('bob', 'secret1')).toBe(true)
    expect(auth.token.value).toBe('jwt-xyz')
  })

  it('logout clears the token', async () => {
    const fetchFn = vi.fn(async () => jsonResponse(200, { token: 'jwt-123' }))
    const auth = useAuth(fetchFn as unknown as typeof fetch)
    await auth.login('alice', 'secret1')
    auth.logout()
    expect(auth.loggedIn.value).toBe(false)
    expect(auth.token.value).toBe('')
  })
})
