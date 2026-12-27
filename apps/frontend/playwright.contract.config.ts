import { defineConfig } from '@playwright/test'
if (!process.env.MC_LEASE_FIXTURE) throw new Error('Use ops/local/contract-review/run.mjs')
export default defineConfig({
  testDir: './e2e',
  testMatch: 'contract-review.spec.ts',
  grep: /signed-in lease/,
  workers: 1,
  timeout: 100000,
  retries: 0,
  reporter: 'list',
  use: { baseURL: 'http://127.0.0.1:37881', trace: 'off', screenshot: 'off', video: 'off' },
})
