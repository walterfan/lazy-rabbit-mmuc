import { defineConfig } from '@playwright/test'

// E2E boots the Go backend (:8750) and the Vite preview/dev server (:5173),
// then drives two browser contexts against a real room.
export default defineConfig({
  testDir: './tests/e2e',
  timeout: 30_000,
  use: {
    baseURL: 'http://localhost:5173',
    testIdAttribute: 'data-test',
  },
  webServer: [
    {
      command: 'cd .. && go run ./cmd/server',
      port: 8750,
      reuseExistingServer: !process.env.CI,
      timeout: 60_000,
    },
    {
      command: 'npm run dev',
      port: 5173,
      reuseExistingServer: !process.env.CI,
      timeout: 60_000,
    },
  ],
})
