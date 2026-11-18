// verify-form-automation.mjs — MC-ZCODE-FORM-AUTOMATION-REVIEW-20261112 independent E2E.
// Reviewer-only walk of the uncommitted form-automation delta on the real walkthrough stack
// (ZITADEL :8080, mcapi :8083 built from the review tree, next dev :3000). mc-alice (OWNER):
//   login (E-2 pattern, password read from secrets at runtime, never printed)
//   → workspace: upload the synthetic .docx fixture through the REAL upload panel (BFF multipart
//     → percent-encoded X-Filename → raw-body API), expect "Đã đăng ký." + latest badge
//   → matter Documents: fill form-data, FIRST save EXPECTED to fail with outcome-unknown
//     (review finding F-FE-01: formDataCreatedSchema requires `revision` but the API createdBody
//     is {id, kind, seq}) — this step PROVES the finding at runtime
//   → reload: the record shows the saved values (the receipted create committed backend-side)
//   → second save = PATCH → expect "Đã lưu."
//   → render with CCCD missing → expect labeled missing-fields alert
//   → fill CCCD, save, render → success link → document detail shows 64-hex sha256
// Screenshots land in MC_VERIFY_SHOTS; results JSON summarizes every assertion.
import { createRequire } from 'node:module'
import { readFileSync, mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const req = createRequire(join(process.env.PW_ROOT, 'noop.js'))
let chromium
for (const cand of ['playwright', 'gsd-pi/node_modules/playwright']) {
  try {
    chromium = req(join(process.env.PW_ROOT, cand)).chromium
    break
  } catch {}
}
if (!chromium) {
  console.error('playwright not found under PW_ROOT=' + process.env.PW_ROOT)
  process.exit(2)
}

const BASE = process.env.MC_E2E4_BASE || 'http://localhost:3000'
const SHOTS = process.env.MC_VERIFY_SHOTS
mkdirSync(SHOTS, { recursive: true })
const users = JSON.parse(readFileSync(process.env.MC_E2E4_USERS, 'utf8'))
const alice = Object.values(users).find((u) => u.username === 'mc-alice')
const DOCX = process.env.MC_VERIFY_DOCX

const results = { steps: [], ok: true }
const step = (name, ok, detail = '') => {
  results.steps.push({ name, ok, detail })
  if (!ok) results.ok = false
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}${detail ? ' — ' + detail : ''}`)
}

const browser = await chromium.launch({ channel: 'chrome', headless: true })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
const page = await ctx.newPage()

async function firstVisible(selectors, timeout = 8000) {
  for (const sel of selectors) {
    try {
      await page.waitForSelector(sel, { state: 'visible', timeout })
      return sel
    } catch {}
  }
  return null
}
const shot = (name) => page.screenshot({ path: join(SHOTS, name), fullPage: true })
const bodyText = () => page.evaluate(() => document.body.innerText)
const SAVE_SEL = 'form[aria-label="Registration form data"] button[type="submit"], form[aria-label="Dữ liệu biểu mẫu đăng ký"] button[type="submit"]'
// Fill a React-controlled input and wait until the panel's dirty flag flips (Save enables).
// A plain page.fill before hydration sets the DOM value without React state.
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

try {
  // ---- login (E-2 pattern) ----
  await page.goto(`${BASE}/login`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  const appBtn = await firstVisible([
    'button:has-text("Sign in")', 'button:has-text("Đăng nhập")',
    'a:has-text("Sign in")', 'a:has-text("Đăng nhập")', 'main button',
  ])
  if (!appBtn) throw new Error('app login button not found')
  await page.click(appBtn)
  await page.waitForURL('**localhost:8080/**', { timeout: 30000 })
  await page.waitForLoadState('domcontentloaded')
  const userSel = await firstVisible(['input[data-testid="username-text-input"]', 'input[name="loginName"]'])
  let passSel = null
  for (const candidate of [alice.username, `${alice.username}@localhost`]) {
    await page.fill(userSel, candidate)
    await page.click('[data-testid="submit-button"]')
    passSel = await firstVisible(['input[data-testid="password-text-input"]', 'input[type="password"]'], 5000)
    if (passSel) break
  }
  if (!passSel) throw new Error('IdP password field not found')
  await page.fill(passSel, alice.password)
  await page.click('[data-testid="submit-button"]')
  await page.waitForURL(`${BASE}/**`, { timeout: 45000 })
  await page.waitForLoadState('domcontentloaded')
  const cookies = await ctx.cookies(BASE)
  step('login-e2e-real-idp', cookies.some((c) => c.name === 'mc_session'))

  // ---- workspace + template upload through the real panel ----
  await page.goto(`${BASE}/workspaces`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  await page.waitForLoadState('networkidle').catch(() => {})
  const wsLink = await page.waitForSelector('a[href^="/workspaces/"]', { timeout: 15000 })
  await wsLink.click()
  await page.waitForLoadState('domcontentloaded')
  await page.waitForLoadState('networkidle').catch(() => {})
  // open the registry disclosure (OWNER-gated): <details><summary>, not a button
  const disc = await firstVisible([
    '#form-templates summary', 'summary:has-text("Form templates")', 'summary:has-text("Biểu mẫu")',
  ])
  step('form-templates-disclosure-visible', !!disc)
  if (disc) await page.click(disc)
  await page.waitForTimeout(300)
  await page.waitForLoadState('networkidle').catch(() => {})
  const uploadForm = await firstVisible([
    'form[aria-label="Register a form template"]', 'form[aria-label="Đăng ký biểu mẫu"]',
  ])
  step('upload-form-visible', !!uploadForm)
  const fileInput = await firstVisible([
    'form[aria-label="Register a form template"] input[type="file"]',
    'form[aria-label="Đăng ký biểu mẫu"] input[type="file"]',
    'input[type="file"]',
  ])
  await page.setInputFiles(fileInput, DOCX)
  const titleSel = await firstVisible([
    'form[aria-label="Register a form template"] input[name="title"]',
    'form[aria-label="Đăng ký biểu mẫu"] input[name="title"]',
    'form input[name="title"]', 'form input[type="text"]',
  ])
  await page.fill(titleSel, 'Giấy đề nghị thay đổi người ĐDN (r1)')
  await shot('01-upload-filled.png')
  await page.click('form[aria-label="Register a form template"] button[type="submit"], form[aria-label="Đăng ký biểu mẫu"] button[type="submit"]')
  // poll for the panel outcome (server action → BFF → API can take >1s; networkidle resolves early)
  let uploadDone = ''
  try {
    await page.waitForSelector('text=/Đã đăng ký\\.|Registered\\.|Registration failed|Chưa xác nhận được kết quả|Outcome not confirmed/', { timeout: 15000 })
    uploadDone = await bodyText()
  } catch { uploadDone = await bodyText() }
  await page.waitForTimeout(1500) // allow router.refresh() to re-render the list
  const wsText = await bodyText()
  await shot('02-after-upload.png')
  step('upload-registered-toast', /Đã đăng ký\.|Registered\./.test(uploadDone), uploadDone.slice(0, 200))
  step('upload-list-row', wsText.includes('Giấy đề nghị thay đổi người ĐDN (r1)'))
  step('upload-latest-badge', /Mới nhất|Latest/i.test(wsText))

  // ---- matter documents: form data first save (EXPECTED outcome-unknown = F-FE-01 proof) ----
  // M1 already carries a record from earlier runs; M2 is fresh, so the first save exercises the
  // receipted CREATE path (where F-FE-01 lives).
  const matterLinks = await page.$$('a[href^="/matters/"]')
  let matterHref = null
  for (const l of matterLinks) {
    const t = (await l.textContent()) || ''
    const h = await l.getAttribute('href')
    if (t.includes('M2') && h && !h.includes('documents')) { matterHref = h; break }
  }
  if (!matterHref) matterHref = await matterLinks[0].getAttribute('href')
  const matterId = matterHref.split('/')[2]
  await page.goto(`${BASE}/matters/${matterId}/documents`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  await page.waitForLoadState('networkidle').catch(() => {})
  const formCard = await firstVisible([
    'form[aria-label="Registration form data"]', 'form[aria-label="Dữ liệu biểu mẫu đăng ký"]',
  ])
  step('form-data-card-visible', !!formCard)
  const companyInput = await firstVisible([
    'input[name="TEN_CONG_TY"]', 'label:has-text("Tên doanh nghiệp") + * input', 'label:has-text("Company name") + * input',
  ])
  step('field-input-found', !!companyInput)
  step('fill-company-dirty', await fillReact('input[name="TEN_CONG_TY"]', 'Công ty TNHH Atlas Review & Con'))
  step('fill-rep-dirty', await fillReact('input[name="NGUOI_DDN_MOI"]', 'Nguyễn Văn Bản Điền (synthetic)'))
  await shot('03-form-data-filled.png')
  await page.click(SAVE_SEL)
  let firstSave = ''
  try {
    await page.waitForSelector('text=/Chưa xác nhận được kết quả|Outcome not confirmed|Đã lưu\\.|Saved\\.|Không thể lưu|Could not save/', { timeout: 20000 })
    firstSave = await bodyText()
  } catch { firstSave = await bodyText() }
  await shot('04-first-save-outcome.png')
  // F-FE-01 runtime proof: the first save fails even though the backend committed.
  step('F-FE-01-first-save-fails-outcome-unknown', /Chưa xác nhận được kết quả|Outcome not confirmed/.test(firstSave), firstSave.includes('Outcome not confirmed') ? 'outcome-unknown alert shown' : firstSave.slice(0, 300))

  // ---- reload: the committed record shows up (input VALUES, not innerText); second save = PATCH ----
  await page.goto(`${BASE}/matters/${matterId}/documents`, { waitUntil: 'domcontentloaded', timeout: 30000 })
  let companyVal = ''
  try {
    await page.waitForFunction(() => {
      const el = document.querySelector('input[name="TEN_CONG_TY"]')
      return el && el.value && el.value.length > 0
    }, { timeout: 15000 })
    companyVal = await page.inputValue('input[name="TEN_CONG_TY"]')
  } catch { companyVal = '' }
  await shot('05-after-reload-record-visible.png')
  step('record-committed-despite-failure', companyVal.includes('Công ty TNHH Atlas Review & Con'), companyVal)
  // hydration settled above; now a CCCD edit makes the record dirty and the PATCH save runs
  step('fill-cccd-dirty', await fillReact('input[name="CCCD_NGUOI_DDN_MOI"]', '012345678901'))
  await page.click(SAVE_SEL)
  let patchDone = ''
  try {
    await page.waitForSelector('text=/Đã lưu\\.|Saved\\.|Không thể lưu|Could not save|Dữ liệu đã cũ|Out of date/', { timeout: 15000 })
    patchDone = await bodyText()
  } catch { patchDone = await bodyText() }
  await shot('06-patch-saved.png')
  step('patch-save-succeeds', /Đã lưu\.|Saved\./.test(patchDone), patchDone.slice(0, 300))

  // ---- render: negative first (missing-fields must list the CCCD label) ----
  step('clear-cccd-dirty', await fillReact('input[name="CCCD_NGUOI_DDN_MOI"]', ''))
  await page.click(SAVE_SEL)
  await page.waitForSelector('text=/Đã lưu\\.|Saved\\./', { timeout: 15000 }).catch(() => {})
  const templateSelect = await firstVisible([
    'section[aria-label="Fill an official form"] select', 'section[aria-label="Điền biểu mẫu chính thức"] select',
    'select',
  ])
  step('template-select-visible', !!templateSelect)
  const options = await page.$$eval('select option', (os) => os.map((o) => ({ value: o.value, label: o.textContent })))
  const target = options.find((o) => o.label.includes('Giấy đề nghị thay đổi người ĐDN (r1)'))
  step('template-option-listed', !!target, JSON.stringify(options).slice(0, 300))
  if (target) {
    await page.selectOption(templateSelect, target.value)
    await page.click('section[aria-label="Fill an official form"] button[type="button"], section[aria-label="Điền biểu mẫu chính thức"] button[type="button"]')
    let missingText = ''
    try {
      await page.waitForSelector('text=/Thiếu trường dữ liệu|Missing fields|Mở biểu mẫu đã điền|Open the filled form|Không thể điền|Could not fill/', { timeout: 20000 })
      missingText = await bodyText()
    } catch { missingText = await bodyText() }
    await shot('07-render-missing-fields.png')
    step('render-missing-fields-alert', /Thiếu trường dữ liệu|Missing fields/.test(missingText), missingText.slice(0, 300))
    step('render-missing-labels-with-code', /Số CCCD \(người mới\) \(CCCD_NGUOI_DDN_MOI\)|ID card number \(new representative\) \(CCCD_NGUOI_DDN_MOI\)/.test(missingText))

    // ---- fill CCCD, save, render positive ----
    step('refill-cccd-dirty', await fillReact('input[name="CCCD_NGUOI_DDN_MOI"]', '012345678901'))
    await page.click(SAVE_SEL)
    await page.waitForSelector('text=/Đã lưu\\.|Saved\\./', { timeout: 15000 }).catch(() => {})
    await page.click('section[aria-label="Fill an official form"] button[type="button"], section[aria-label="Điền biểu mẫu chính thức"] button[type="button"]')
    let okText = ''
    try {
      await page.waitForSelector('text=/Mở biểu mẫu đã điền|Open the filled form|Thiếu trường dữ liệu|Missing fields|Không thể điền|Could not fill/', { timeout: 25000 })
      okText = await bodyText()
    } catch { okText = await bodyText() }
    await shot('08-render-success.png')
    step('render-success-link', /Mở biểu mẫu đã điền|Open the filled form/.test(okText), okText.slice(0, 300))

    // ---- document detail: sha256 + downloaded bytes carry the filled values ----
    const docLink = await page.$eval('a:has-text("Mở biểu mẫu đã điền"), a:has-text("Open the filled form")', (a) => a.getAttribute('href')).catch(() => null)
    step('render-doc-link-href', !!docLink, String(docLink))
    if (docLink) {
      await page.goto(`${BASE}${docLink}`, { waitUntil: 'domcontentloaded', timeout: 30000 })
      await page.waitForLoadState('networkidle').catch(() => {})
      text = await bodyText()
      await shot('09-rendered-document-detail.png')
      const sha = text.match(/[0-9a-f]{64}/)
      step('rendered-version-sha-visible', !!sha, sha ? sha[0].slice(0, 16) + '…' : 'none')
      const dlHref = await page.$$eval('a[href*="/content"]', (as) => as.map((a) => a.getAttribute('href'))).catch(() => [])
      step('version-download-link-present', (dlHref || []).length > 0, JSON.stringify(dlHref).slice(0, 200))
      if ((dlHref || []).length > 0) {
        const res = await ctx.request.get(`${BASE}${dlHref[0]}`)
        const buf = Buffer.from(await res.body())
        step('download-content-ok', res.ok() && buf.length > 300, `${res.status()} ${buf.length}B`)
        // inflateRaw both zip members and inspect word/document.xml
        const zlib = await import('node:zlib')
        let xmlOut = ''
        for (let i = 0; i < buf.length - 4; i++) {
          if (buf[i] === 0x50 && buf[i + 1] === 0x4b) {
            try {
              const out = zlib.inflateRawSync(buf.subarray(i + 30))
              if (out.length > 50 && out.toString('utf8').includes('w:document')) { xmlOut = out.toString('utf8'); break }
            } catch {}
          }
        }
        step('download-xml-has-filled-company', xmlOut.includes('Công ty TNHH Atlas Review &amp; Con') || xmlOut.includes('Công ty TNHH Atlas Review & Con'))
        step('download-xml-has-cccd', xmlOut.includes('012345678901'))
        step('download-xml-no-leftover-tokens', !xmlOut.includes('{{'))
      }
    }
  }
} catch (err) {
  step('unexpected-error', false, String(err && err.message ? err.message : err))
  await shot('99-error.png').catch(() => {})
}
await browser.close()
writeFileSync(join(SHOTS, 'verify-form-automation-results.json'), JSON.stringify(results, null, 2))
process.exitCode = results.ok ? 0 : 1
