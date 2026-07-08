import { computed, ref } from 'vue'

// Allow injecting fetch for testing.
export type FetchFn = typeof fetch

export function useAuth(fetchFn?: FetchFn) {
  const doFetch = fetchFn ?? ((...a: Parameters<typeof fetch>) => fetch(...a))
  const token = ref('')
  const username = ref('')
  const errorMessage = ref('')

  const loggedIn = computed(() => token.value !== '')

  async function post(path: string, body: unknown): Promise<Record<string, unknown>> {
    const resp = await doFetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
    const data = (await resp.json().catch(() => ({}))) as Record<string, unknown>
    if (!resp.ok) {
      throw new Error((data.error as string) || `request failed (${resp.status})`)
    }
    return data
  }

  async function signup(user: string, password: string): Promise<boolean> {
    errorMessage.value = ''
    try {
      await post('/api/signup', { username: user, password })
      return true
    } catch (e) {
      errorMessage.value = e instanceof Error ? e.message : 'signup failed'
      return false
    }
  }

  async function login(user: string, password: string): Promise<boolean> {
    errorMessage.value = ''
    try {
      const data = await post('/api/login', { username: user, password })
      token.value = (data.token as string) || ''
      username.value = user
      return token.value !== ''
    } catch (e) {
      errorMessage.value = e instanceof Error ? e.message : 'login failed'
      return false
    }
  }

  function logout() {
    token.value = ''
    username.value = ''
  }

  return { token, username, errorMessage, loggedIn, signup, login, logout }
}
