import { test, expect, type Page } from '@playwright/test'

// Unique 6-digit room per test run (rule: 6–9 digits).
function room() {
  return String(100000 + Math.floor(Math.random() * 900000))
}

async function join(page: Page, r: string, name: string, password?: string) {
  await page.goto('/')
  await page.getByTestId('room').fill(r)
  await page.getByTestId('name').fill(name)
  if (password) await page.getByTestId('password').fill(password)
  await page.getByTestId('join').click()
}

// M0: entry screen renders with a disabled Join.
test('M0: entry screen shows inputs and disabled Join', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByTestId('room')).toBeVisible()
  await expect(page.getByTestId('name')).toBeVisible()
  await expect(page.getByTestId('password')).toBeVisible()
  await expect(page.getByTestId('join')).toBeDisabled()
})

// Deep link: /rooms/<number> prefills the room and joining updates the URL.
test('deep link /rooms/<number> prefills room and syncs URL on join', async ({ page }) => {
  const r = room()
  await page.goto(`/rooms/${r}`)
  await expect(page.getByTestId('room')).toHaveValue(r)
  await page.getByTestId('name').fill('alice')
  await page.getByTestId('join').click()
  await expect(page.getByTestId('occupant')).toHaveCount(1)
  await expect(page).toHaveURL(new RegExp(`/rooms/${r}$`))
})

// M1: two contexts join, each sees the other; one leaves and roster updates.
test('M1: two users join and see each other; leave updates roster', async ({ browser }) => {
  const r = room()
  const ctxA = await browser.newContext()
  const ctxB = await browser.newContext()
  const a = await ctxA.newPage()
  const b = await ctxB.newPage()

  await join(a, r, 'alice')
  await expect(a.getByTestId('occupant')).toHaveCount(1)

  await join(b, r, 'bob')
  await expect(b.getByTestId('occupant')).toHaveCount(2)
  await expect(a.getByTestId('occupant')).toHaveCount(2)

  await b.getByTestId('qm-leave').click()
  await expect(a.getByTestId('occupant')).toHaveCount(1)

  await ctxA.close()
  await ctxB.close()
})

// M2: message from A appears for B; ordering consistent.
test('M2: real-time messaging', async ({ browser }) => {
  const r = room()
  const ctxA = await browser.newContext()
  const ctxB = await browser.newContext()
  const a = await ctxA.newPage()
  const b = await ctxB.newPage()
  await join(a, r, 'alice')
  await join(b, r, 'bob')
  await expect(a.getByTestId('occupant')).toHaveCount(2)

  await a.getByTestId('composer').fill('hello')
  await a.getByTestId('send').click()

  await expect(b.getByTestId('message')).toContainText('alice')
  await expect(b.getByTestId('message')).toContainText('hello')

  await ctxA.close()
  await ctxB.close()
})

// M3: password protected room — wrong then correct.
test('M3: password protected join', async ({ browser }) => {
  const r = room()
  const ctxA = await browser.newContext()
  const ctxB = await browser.newContext()
  const host = await ctxA.newPage()
  const joiner = await ctxB.newPage()

  await join(host, r, 'alice', 'secret')
  await expect(host.getByTestId('occupant')).toHaveCount(1)

  // Wrong (valid-format) password -> stays on entry with error.
  await join(joiner, r, 'bob', 'wrong1')
  await expect(joiner.getByTestId('error')).toBeVisible()
  await expect(joiner.getByTestId('join')).toBeVisible()

  // Retry with correct password -> admitted.
  await joiner.getByTestId('password').fill('secret')
  await joiner.getByTestId('join').click()
  await expect(joiner.getByTestId('occupant')).toHaveCount(2)

  await ctxA.close()
  await ctxB.close()
})

// Room number rule: a 3-digit room is rejected client-side (Join disabled).
test('entry screen rejects a too-short room number', async ({ page }) => {
  await page.goto('/')
  await page.getByTestId('room').fill('123')
  await page.getByTestId('name').fill('alice')
  await expect(page.getByTestId('room-invalid')).toBeVisible()
  await expect(page.getByTestId('join')).toBeDisabled()
})

// Settings page shows the effective policy fetched from the server.
test('settings page shows server policy', async ({ page }) => {
  await page.goto('/')
  await page.getByTestId('nav-setting').click()
  await expect(page.getByTestId('settings-list')).toBeVisible()
  await expect(page.getByTestId('set-guests')).toBeVisible()
})

// Auth: signup then login, then join carries the identity (name field hidden).
test('signup, login, and join as the authenticated user', async ({ page }) => {
  const user = 'e2e' + Math.floor(Math.random() * 1_000_000)
  await page.goto('/')
  await page.getByTestId('nav-signup').click()
  await page.getByTestId('auth-username').fill(user)
  await page.getByTestId('auth-password').fill('secret1')
  await page.getByTestId('auth-submit').click()

  // After signup+auto-login we return to entry; the name field is hidden.
  await expect(page.getByTestId('nav-user')).toContainText(user)
  await expect(page.getByTestId('name')).toHaveCount(0)

  await page.getByTestId('room').fill(room())
  await page.getByTestId('join').click()
  await expect(page.getByTestId('occupant')).toContainText(user)
})

// Host kicks a second occupant, who returns to the entry screen.
test('host kicks an occupant who returns to entry', async ({ browser }) => {
  const r = room()
  const ctxA = await browser.newContext()
  const ctxB = await browser.newContext()
  const host = await ctxA.newPage()
  const bob = await ctxB.newPage()

  await join(host, r, 'alice')
  await join(bob, r, 'bob')
  await expect(host.getByTestId('occupant')).toHaveCount(2)

  // Host selects bob and kicks.
  await host.getByRole('radio').first().check()
  await host.getByTestId('qm-kickoff').click()

  // Bob is returned to the entry screen with a message; host roster shrinks.
  await expect(bob.getByTestId('error')).toContainText('removed')
  await expect(host.getByTestId('occupant')).toHaveCount(1)

  await ctxA.close()
  await ctxB.close()
})
