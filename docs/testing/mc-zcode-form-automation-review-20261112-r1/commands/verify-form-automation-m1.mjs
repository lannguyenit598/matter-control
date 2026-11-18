// verify-form-automation-m1.mjs — review E2E part 2: PATCH save + render paths on M1.
// M1 carries the form_data record committed during the first-save proof (outcome-unknown +
// committed). This walk proves the PATCH (CAS) save, the missing-fields render rejection with
// labels, the successful render → document + immutable version, and the downloaded bytes.
import { createRequire } from 'node:module'
import { readFileSync, mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { deflateRawSync, inflateRawSync } from 'node:zlib'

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
const SAVE_SEL = 'form[aria-label="Registration form data"] button[type="submit"], form[aria-label="Dữ liệu biểu mẫu đăng ký"] button[type="submit"]'
const RENDER_SEL = 'section[aria-label="Fill an official form"] button[type="button"], section[aria-label="Điền biểu mẫu chính thức"] button[type="button"]'
async function fillReact(sel, value) {
  for (let i = 0; i < 12; i++) {
    await page.fill(sel, value)
    try {
      await page.waitForSelector(`${SAVE_SEL}:not([disabled])`, { timeout: 1200 })
      return true
    } catch {}
  }
  return false
}
async function clickWhenEnabled(sel, labelOk = /Đã lưu\.|Saved\./) {
  // poll-click: wait enabled, click, tolerate the dirty flag flipping under us
  for (let i = 0; i < 10; i++) {
    try {
      await page.waitForSelector(`${sel}:not([disabled])`, { timeout: 2000 })
      await page.click(sel, { timeout: 1500 })
      return true
    } catch {}
  }
  return false
}

try {
  // ---- login ----
  await page.goto(`${BASE}/login`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  const appBtn = await page.waitForSelector('a:has-text("Sign in"), a:has-text("Đăng nhập"), button:has-text("Sign in")', { timeout: 15000 })
  await appBtn.click()
  await page.waitForURL('**localhost:8080/**', { timeout: 30000 })
  await page.waitForLoadState('domcontentloaded')
  const userSelStr = 'input[data-testid="username-text-input"], input[name="loginName"]'
  await page.waitForSelector(userSelStr, { timeout: 15000 })
  let ok = false
  for (const candidate of [alice.username, `${alice.username}@localhost`]) {
    await page.fill(userSelStr, candidate)
    await page.click('[data-testid="submit-button"]')
    const passSelStr = 'input[data-testid="password-text-input"], input[type="password"]'
    const passSel = await page.waitForSelector(passSelStr, { timeout: 5000 }).catch(() => null)
    if (passSel) {
      await page.fill(passSelStr, alice.password)
      await page.click('[data-testid="submit-button"]')
      ok = true
      break
    }
  }
  if (!ok) throw new Error('IdP password field not found')
  await page.waitForURL(`${BASE}/**`, { timeout: 45000 })
  step('login', true)

  // ---- M1 documents (record exists: company+rep from the first-save proof) ----
  await page.goto(`${BASE}/workspaces`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  const wsLink = await page.waitForSelector('a[href^="/workspaces/"]', { timeout: 15000 })
  await wsLink.click()
  const m1 = await page.waitForSelector('a:has-text("M1 — Share purchase")', { timeout: 15000 })
  const m1Href = await m1.getAttribute('href')
  const matterId = m1Href.split('/')[2]
  await page.goto(`${BASE}/matters/${matterId}/documents`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  await page.waitForFunction(() => {
    const el = document.querySelector('input[name="TEN_CONG_TY"]')
    return el && el.value && el.value.length > 0
  }, { timeout: 20000 })
  const company = await page.inputValue('input[name="TEN_CONG_TY"]')
  const rep = await page.inputValue('input[name="NGUOI_DDN_MOI"]')
  const cccdBefore = await page.inputValue('input[name="CCCD_NGUOI_DDN_MOI"]')
  step('record-loaded-from-committed-create', company.includes('Công ty TNHH Atlas Review & Con') && rep.length > 0 && cccdBefore === '', `cccd='${cccdBefore}'`)

  // ---- negative render first: CCCD empty in the SAVED record → labeled missing-fields ----
  const SEL_SEL = 'section[aria-label="Fill an official form"] select'
  await page.waitForSelector(SEL_SEL, { timeout: 10000 })
  const options = await page.$$eval(`${SEL_SEL} option`, (os) => os.map((o) => ({ value: o.value, label: o.textContent })))
  const target = options.find((o) => o.value !== '' && o.label.includes('Giấy đề nghị thay đổi người ĐDN'))
  step('template-option-listed', !!target, JSON.stringify(options).slice(0, 200))
  if (!target) throw new Error('template option not found')
  await page.selectOption(SEL_SEL, target.value)
  await page.waitForSelector(`${RENDER_SEL}:not([disabled])`, { timeout: 8000 })
  await page.click(RENDER_SEL)
  let missText = ''
  try {
    await page.waitForSelector('text=/Thiếu trường dữ liệu|Missing fields|Mở biểu mẫu đã điền|Open the filled form/', { timeout: 25000 })
    missText = await page.evaluate(() => document.body.innerText)
  } catch { missText = await page.evaluate(() => document.body.innerText) }
  await shot('11-render-missing.png')
  step('render-missing-fields-alert', /Thiếu trường dữ liệu|Missing fields/.test(missText))
  step('render-missing-label-with-code', /CCCD_NGUOI_DDN_MOI/.test(missText) && /(Số CCCD|ID card number)/.test(missText))

  // ---- PATCH save: fill CCCD → Save → "Đã lưu." (CAS path, etag from page read) ----
  step('fill-cccd-dirty', await fillReact('input[name="CCCD_NGUOI_DDN_MOI"]', '012345678901'))
  step('patch-save-click', await clickWhenEnabled(SAVE_SEL))
  let savedText = ''
  try {
    await page.waitForSelector('text=/Đã lưu\\.|Saved\\.|Không thể lưu|Could not save|Dữ liệu đã cũ|Out of date/', { timeout: 20000 })
    savedText = await page.evaluate(() => document.body.innerText)
  } catch { savedText = await page.evaluate(() => document.body.innerText) }
  await shot('12-patch-saved.png')
  step('patch-save-succeeds', /Đã lưu\.|Saved\./.test(savedText), savedText.slice(0, 120))

  // ---- positive render ----
  await page.waitForSelector(`${RENDER_SEL}:not([disabled])`, { timeout: 8000 })
  await page.click(RENDER_SEL)
  let okText = ''
  try {
    await page.waitForSelector('text=/Mở biểu mẫu đã điền|Open the filled form|Thiếu trường dữ liệu|Missing fields/', { timeout: 25000 })
    okText = await page.evaluate(() => document.body.innerText)
  } catch { okText = await page.evaluate(() => document.body.innerText) }
  await shot('13-render-success.png')
  step('render-success-link', /Mở biểu mẫu đã điền|Open the filled form/.test(okText))

  // ---- document detail: sha256 + downloaded bytes carry the filled values ----
  const docHref = await page.$eval('a:has-text("Mở biểu mẫu đã điền"), a:has-text("Open the filled form")', (a) => a.getAttribute('href')).catch(() => null)
  step('render-doc-link-href', !!docHref, String(docHref))
  if (docHref) {
    await page.goto(`${BASE}${docHref}`, { waitUntil: 'domcontentloaded', timeout: 30000 })
    await page.waitForLoadState('networkidle').catch(() => {})
    const text = await page.evaluate(() => document.body.innerText)
    await shot('14-rendered-document-detail.png')
    const sha = text.match(/[0-9a-f]{64}/)
    step('rendered-version-sha-visible', !!sha, sha ? sha[0].slice(0, 16) + '…' : 'none')
    const dlHrefs = await page.$$eval('a[href*="/content"]', (as) => as.map((a) => a.getAttribute('href'))).catch(() => [])
    step('version-download-link-present', (dlHrefs || []).length > 0, JSON.stringify(dlHrefs).slice(0, 120))
    if ((dlHrefs || []).length > 0) {
      const res = await ctx.request.get(`${BASE}${dlHrefs[0]}`)
      const buf = Buffer.from(await res.body())
      step('download-content-ok', res.ok() && buf.length > 300, `${res.status()} ${buf.length}B`)
      let xmlOut = ''
      for (let i = 0; i < buf.length - 30; i++) {
        if (buf[i] === 0x50 && buf[i + 1] === 0x4b && (buf[i + 2] === 3 || buf[i + 2] === 7)) {
          try {
            const out = inflateRawSync(buf.subarray(i + 30))
            const s = out.toString('utf8')
            if (s.includes('w:document')) { xmlOut = s; break }
          } catch {}
        }
      }
      step('download-xml-has-filled-company', xmlOut.includes('Công ty TNHH Atlas Review &amp; Con') || xmlOut.includes('Công ty TNHH Atlas Review & Con'))
      step('download-xml-has-cccd', xmlOut.includes('012345678901'))
      step('download-xml-no-leftover-tokens', xmlOut.length > 0 && !xmlOut.includes('{{'))
    }
  }
} catch (err) {
  step('unexpected-error', false, String(err && err.message ? err.message : err))
  await shot('99-error.png').catch(() => {})
}
await browser.close()
writeFileSync(join(SHOTS, 'verify-form-automation-m1-results.json'), JSON.stringify(results, null, 2))
process.exitCode = results.ok ? 0 : 1
