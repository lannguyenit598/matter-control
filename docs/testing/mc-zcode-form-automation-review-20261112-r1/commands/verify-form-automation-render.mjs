// verify-form-automation-render.mjs — review E2E part 3: positive render + document + download.
// Precondition: the M1 fixture record carries all three template fields (CCCD set directly in the
// synthetic fixture DB because the UI PATCH is blocked by finding F-BE-01 — disclosed in the
// report). This walk proves: template select → RenderForm → document + immutable version with a
// visible sha256 → downloaded bytes contain the filled, escaped values with no leftover tokens.
import { createRequire } from 'node:module'
import { readFileSync, mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { inflateRawSync } from 'node:zlib'

const req = createRequire(join(process.env.PW_ROOT, 'noop.js'))
let chromium
for (const cand of ['playwright', 'gsd-pi/node_modules/playwright']) {
  try { chromium = req(join(process.env.PW_ROOT, cand)).chromium; break } catch {}
}
if (!chromium) { console.error('playwright not found'); process.exit(2) }

const BASE = process.env.MC_E2E4_BASE || 'http://localhost:3000'
const SHOTS = process.env.MC_VERIFY_SHOTS
mkdirSync(SHOTS, { recursive: true })
const users = JSON.parse(readFileSync(process.env.MC_E2E4_USERS, 'utf8'))
const alice = Object.values(users).find((u) => u.username === 'mc-alice')

const results = { steps: [], ok: true }
const step = (name, ok, detail = '') => {
  results.steps.push({ name, ok, detail })
  if (!ok) results.ok = false
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}${detail ? ' — ' + String(detail).slice(0, 160) : ''}`)
}

const browser = await chromium.launch({ channel: 'chrome', headless: true })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
const page = await ctx.newPage()
const shot = (name) => page.screenshot({ path: join(SHOTS, name), fullPage: true })

try {
  await page.goto(`${BASE}/login`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  await page.click('a:has-text("Sign in")')
  await page.waitForURL('**localhost:8080/**', { timeout: 30000 })
  await page.fill('input[data-testid="username-text-input"]', alice.username)
  await page.click('[data-testid="submit-button"]')
  await page.fill('input[type="password"]', alice.password)
  await page.click('[data-testid="submit-button"]')
  await page.waitForURL(`${BASE}/**`, { timeout: 45000 })
  step('login', true)

  await page.goto(`${BASE}/workspaces`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  const wsHref = await page.$eval('a[href^="/workspaces/"]', (a) => a.getAttribute('href'))
  await page.goto(`${BASE}${wsHref}`)
  const m1Href = await page.$eval('a[href^="/matters/"]', (a) => a.getAttribute('href'))
  await page.goto(`${BASE}/matters/${m1Href.split('/')[2]}/documents`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  const cccd = await page.inputValue('input[name="CCCD_NGUOI_DDN_MOI"]')
  step('fixture-record-has-cccd', cccd === '012345678901', `cccd='${cccd}'`)

  const SEL_SEL = 'section[aria-label="Fill an official form"] select'
  await page.waitForSelector(SEL_SEL, { timeout: 10000 })
  const options = await page.$$eval(`${SEL_SEL} option`, (os) => os.map((o) => ({ value: o.value, label: o.textContent })))
  const target = options.find((o) => o.value !== '' && o.label.includes('Giấy đề nghị thay đổi người ĐDN'))
  step('template-option-listed', !!target)
  if (!target) throw new Error('template option not found')
  await page.selectOption(SEL_SEL, target.value)
  const RENDER_SEL = 'section[aria-label="Fill an official form"] button[type="button"]'
  await page.waitForSelector(`${RENDER_SEL}:not([disabled])`, { timeout: 10000 })
  await page.click(RENDER_SEL)
  let okText = ''
  try {
    await page.waitForSelector('text=/Mở biểu mẫu đã điền|Open the filled form|Thiếu trường dữ liệu|Missing fields|Không thể điền|Could not fill/', { timeout: 30000 })
    okText = await page.evaluate(() => document.body.innerText)
  } catch { okText = await page.evaluate(() => document.body.innerText) }
  await shot('21-render-success.png')
  step('render-success-link', /Mở biểu mẫu đã điền|Open the filled form/.test(okText), okText.slice(0, 200))

  const docHref = await page.$eval('a:has-text("Mở biểu mẫu đã điền"), a:has-text("Open the filled form")', (a) => a.getAttribute('href')).catch(() => null)
  step('render-doc-link-href', !!docHref, String(docHref))
  if (docHref) {
    await page.goto(`${BASE}${docHref}`, { waitUntil: 'domcontentloaded', timeout: 30000 })
    await page.waitForLoadState('networkidle').catch(() => {})
    const text = await page.evaluate(() => document.body.innerText)
    await shot('22-rendered-document-detail.png')
    const sha = text.match(/[0-9a-f]{64}/)
    step('rendered-version-sha-visible', !!sha, sha ? sha[0].slice(0, 16) + '…' : 'none')
    step('rendered-docx-in-documents-list', /Giấy đề nghị|\.docx/i.test(text))
    const dlHrefs = await page.$$eval('a[href*="/content"]', (as) => as.map((a) => a.getAttribute('href'))).catch(() => [])
    step('version-download-link-present', (dlHrefs || []).length > 0, JSON.stringify(dlHrefs).slice(0, 140))
    if ((dlHrefs || []).length > 0) {
      const res = await ctx.request.get(`${BASE}${dlHrefs[0]}`)
      const buf = Buffer.from(await res.body())
      step('download-content-ok', res.ok() && buf.length > 300, `${res.status()} ${buf.length}B`)
      let xmlOut = ''
      for (let i = 0; i < buf.length - 30; i++) {
        if (buf[i] === 0x50 && buf[i + 1] === 0x4b && buf[i + 2] === 0x03 && buf[i + 3] === 0x04) {
          const nameLen = buf.readUInt16LE(i + 26)
          const extraLen = buf.readUInt16LE(i + 28)
          try {
            const out = inflateRawSync(buf.subarray(i + 30 + nameLen + extraLen))
            const s = out.toString('utf8')
            if (s.includes('w:document')) { xmlOut = s; break }
          } catch {}
        }
      }
      step('download-xml-has-filled-company', xmlOut.includes('Công ty TNHH Atlas Review &amp; Con') || xmlOut.includes('Công ty TNHH Atlas Review & Con'))
      step('download-xml-has-rep', xmlOut.includes('Nguyễn Văn Bản Điền (synthetic)'))
      step('download-xml-has-cccd', xmlOut.includes('012345678901'))
      step('download-xml-no-leftover-tokens', xmlOut.length > 0 && !xmlOut.includes('{{'))
    }
  }
} catch (err) {
  step('unexpected-error', false, String(err && err.message ? err.message : err))
  await shot('99-error.png').catch(() => {})
}
await browser.close()
writeFileSync(join(SHOTS, 'verify-form-automation-render-results.json'), JSON.stringify(results, null, 2))
process.exitCode = results.ok ? 0 : 1
