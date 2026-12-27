import type { BrowserContext, Page, Locator } from '@playwright/test'
import { expect, guardCsp, test } from './fixtures'

test('an unavailable review exposes no Matter navigation, files or findings', async ({ page }) => {
  const requests: string[] = []
  page.on('request', (r) => {
    if (new URL(r.url()).pathname.startsWith('/matters/')) requests.push(r.url())
  })
  await page.goto('/review-packages/018e8846-caee-7c9a-90ce-9a07251b66e1')
  await expect(
    page
      .getByText(/Review unavailable|Sign-in required|Không thể truy cập gói rà|Cần đăng nhập/i)
      .first(),
  ).toBeVisible()
  await page.keyboard.press('Tab')
  await expect(page.locator('a[href*="/matters/"],a[download],textarea')).toHaveCount(0)
  expect(requests).toEqual([])
})

const lease = process.env.MC_LEASE_FIXTURE
if (lease)
  test('signed-in lease from missing annex through the first recorded send', async ({
    browser,
    baseURL,
  }, info) => {
    const { path, users, main, annex, after, revisedAnnex } = JSON.parse(lease)
    const violations: string[] = []
    const contexts: BrowserContext[] = []
    async function signIn(name: string, target = path) {
      const ctx = await browser.newContext({ baseURL, timezoneId: 'UTC' })
      contexts.push(ctx)
      const p = await ctx.newPage()
      p.setDefaultTimeout(5500)
      await guardCsp(p, violations)
      await p.goto('/api/auth/login?returnTo=' + encodeURIComponent(target))
      await p.getByRole('button', { name, exact: true }).click()
      await p.waitForURL(baseURL + target)
      return p
    }
    const text = (p: Page, s: string) => p.getByText(s, { exact: true })
    const button = (p: Page, s: string) => p.getByRole('button', { name: s, exact: true })
    const form = (p: Page, s: string) => p.locator('form').filter({ has: button(p, s) })
    const field = (f: Locator, name: string) => f.locator('[name="' + name + '"]')
    async function fill(f: Locator, values: Record<string, string>) {
      for (const [name, value] of Object.entries(values)) await field(f, name).fill(value)
    }
    async function select(f: Locator, name: string, v: string) {
      await field(f, name).selectOption(v)
    }
    async function tick(f: Locator, ...names: string[]) {
      for (const name of names) await field(f, name).check()
    }
    async function open(p: Page, title: string) {
      const summary = text(p, title)
      await expect(summary).toBeVisible()
      await expect(async () => {
        if (await summary.evaluate((el) => el.parentElement?.hasAttribute('open'))) return
        await summary.press('Enter')
        await expect(summary.locator('..')).toHaveAttribute('open', '', { timeout: 500 })
      }).toPass({ timeout: 4500 })
    }
    async function submit(p: Page, label: string) {
      const b = button(p, label)
      const history = p
        .locator('summary')
        .filter({ hasText: /History/ })
        .first()
      const previous = label === 'Submit and close review' ? '' : await history.textContent()
      await b.press('Enter')
      if (previous) await expect(history).not.toHaveText(previous, { timeout: 6000 })
      else await expect(b).toBeHidden()
    }
    try {
      const editor = await signIn('Editor')
      await expect(editor.getByRole('heading', { name: 'Lease handover' })).toBeVisible()
      const approve = button(editor, 'Approve this revision at D1')
      await field(form(editor, 'Approve this revision at D1'), 'reviewed').focus()
      await editor.keyboard.press('Space')
      await editor.keyboard.press('Tab')
      await expect(approve).toBeFocused()
      await editor.keyboard.press('Enter')
      await expect(approve).toBeHidden()
      await open(editor, 'Add an issue')
      const issue = form(editor, 'Record issue')
      await select(issue, 'class', 'B')
      await fill(issue, {
        number: '2.1',
        cluster: 'Rent',
        step: 'Handover',
        evidence: 'Minutes',
        consequence: 'Early rent',
        treatment: 'Revise both dates',
        question: 'Start date?',
        commercialReason: 'Commercial threshold',
        reference0: 'Clause 5',
      })
      await select(issue, 'version0', main)
      await button(editor, 'Add location').click()
      await fill(issue, { reference1: 'Annex 2 row 4' })
      await select(issue, 'missing1', users.Editor)
      await submit(editor, 'Record issue')
      await expect(editor.getByText(/Annex 2 row 4 · Missing file/)).toBeVisible()
      await expect(text(editor, 'Dispatch blocked')).toBeVisible()
      await open(editor, 'Revise and recheck source')
      await select(issue, 'version1', annex)
      await select(issue, 'missing1', '')
      await submit(editor, 'Record issue')
      await expect(text(editor, 'Dispatch blocked')).toHaveCount(0)
      const owner = await signIn('Owner')
      async function grant() {
        await open(owner, 'Grant a new review')
        const g = form(owner, 'Grant package access')
        await select(g, 'reviewer', users.Reviewer)
        await tick(g, 'neutral', 'independent')
        await fill(g, { reason: 'Independent reading' })
        await submit(owner, 'Grant package access')
        const link = owner.getByText(/^\/review-packages\//)
        await expect(link).toBeVisible()
        return (await link.innerText()).trim()
      }
      const first = await grant()
      const reviewer = await signIn('Reviewer', first)
      await expect(text(reviewer, 'lease0.docx')).toBeVisible()
      await expect(reviewer.locator('a[href*="/matters/"]')).toHaveCount(0)
      await expect(reviewer.getByText('Revise both dates')).toHaveCount(0)
      await reviewer.locator('[name=position0]').fill('Private work')
      const oldFile = await text(reviewer, 'lease0.docx').getAttribute('href')
      expect((await reviewer.request.get(oldFile!)).ok()).toBe(true)
      await fill(form(owner, 'Revoke'), { reason: 'Access test' })
      await submit(owner, 'Revoke')
      await reviewer.bringToFront()
      await expect(text(reviewer, 'Review unavailable.')).toBeVisible({ timeout: 12500 })
      await expect(reviewer.locator('textarea,a[download]')).toHaveCount(0)
      expect((await reviewer.request.get(oldFile!)).status()).toBe(404)
      const replacement = await grant()
      expect(replacement).not.toBe(first)
      await reviewer.goto(replacement)
      const review = form(reviewer, 'Submit and close review')
      await fill(review, {
        location0: 'Clause 5',
        position0: 'Rent on handover',
        reason0: 'Align annex',
      })
      await tick(review, 'independent')
      await submit(reviewer, 'Submit and close review')
      await expect(text(reviewer, 'Response recorded. Review closed.')).toBeVisible()
      await owner.reload()
      const compare = form(owner, 'Record comparison')
      await field(compare, 'issue0').selectOption({ index: 1 })
      await select(compare, 'kind0', 'AGREE')
      await fill(compare, { why0: 'Aligned' })
      await submit(owner, 'Record comparison')
      await editor.reload()
      async function preview() {
        const d2 = form(editor, 'Preview D2 set')
        await d2.locator('select[name^=choice]').selectOption('REVISE')
        for (const [key, val] of Object.entries({
          terms: 'Rent from handover',
          reason: 'Match annex',
          alternatives: 'Signing',
          conditions: 'Both dates',
        }))
          await d2.locator('input[name^=' + key + ']').fill(val)
        await button(editor, 'Preview D2 set').click()
        await tick(form(editor, 'Confirm D2 set'), 'confirm')
      }
      await preview()
      const delegation = owner
        .locator('section')
        .filter({ has: owner.getByRole('heading', { name: 'D2 · Editor', exact: true }) })
      await delegation.locator('summary').press('Enter')
      const appointment = form(owner, 'Save appointment')
      await select(appointment, 'delegate', users.Checker)
      await fill(appointment, { reason: 'Temporary appointment' })
      await submit(owner, 'Save appointment')
      await button(editor, 'Confirm D2 set').click()
      await expect(editor.getByText(/Not permitted|Out of date/).first()).toBeVisible()
      await owner
        .getByRole('heading', { name: 'D2 · Checker', exact: true })
        .locator('..')
        .locator('summary')
        .press('Enter')
      await select(appointment, 'delegate', users.Editor)
      await fill(appointment, { reason: 'Restored after review' })
      await submit(owner, 'Save appointment')
      await editor.reload()
      await expect(text(editor, 'Revision check')).toHaveCount(0)
      await preview()
      await submit(editor, 'Confirm D2 set')
      await expect(text(editor, 'Revision check')).toBeVisible()
      async function inspect(version: string) {
        await open(editor, 'Select Word versions and actual editors')
        const f = form(editor, 'Inspect files')
        await select(f, 'after0', after)
        await select(f, 'after1', version)
        await select(f, 'editor0', users.Editor)
        await select(f, 'editor1', users.Editor)
        await submit(editor, 'Inspect files')
        await expect(button(editor, 'Record verification')).toHaveCount(0)
        await expect(editor.getByText(/Editors cannot verify/)).toBeVisible()
      }
      await inspect(annex)
      const checker = await signIn('Checker')
      const verify = form(checker, 'Record verification')
      await tick(verify, 'location0', 'rendered')
      await field(verify, 'issue0').selectOption({ index: 1 })
      await fill(verify, { reason: 'Signing date remains' })
      await submit(checker, 'Record verification')
      await expect(checker.getByText(/D3 · Recheck required/)).toBeVisible()
      const historyCount = (p: Page) =>
        p
          .locator('summary')
          .filter({ hasText: /History/ })
          .first()
      const beforeHandover = await historyCount(checker).innerText()
      const viewer = await signIn('Viewer')
      await expect(viewer.getByRole('heading', { name: 'Not permitted' })).toBeVisible()
      await expect(viewer.getByText(/Signing date remains|Lease handover/)).toHaveCount(0)
      const start = Date.now()
      const colleague = await signIn('Colleague')
      const step = colleague
        .locator('section')
        .filter({ has: colleague.getByRole('heading', { name: /Step 5 · Correct and recheck/ }) })
      await expect(step).toContainText('Editor')
      await expect(step).toContainText('Annex 2 row 4 · Signing date remains')
      const ms = Date.now() - start
      info.annotations.push({ type: 'automated handover ms', description: String(ms) })
      console.log('Lease handover readback ms', ms)
      await expect(historyCount(colleague)).toHaveText(beforeHandover)
      await editor.reload()
      await expect(historyCount(editor)).toHaveText(beforeHandover)
      await inspect(revisedAnnex)
      await checker.reload()
      await tick(verify, 'location0', 'location1', 'rendered')
      for (const name of ['issue0', 'issue1']) await field(verify, name).selectOption({ index: 1 })
      await submit(checker, 'Record verification')
      await expect(checker.getByText(/D3 · Preflight pending/)).toBeVisible()
      await open(checker, 'Check package and internal summary')
      const pf = form(checker, 'Run preflight')
      await fill(pf, { recipients: 'b@example.test', summary: 'Both dates match' })
      await tick(pf, 'visual', 'names', 'annexes')
      await submit(checker, 'Run preflight')
      await expect(checker.getByText(/Eligible for D3/)).toBeVisible()
      await expect(button(checker, 'Approve D3')).toHaveCount(0)
      await owner.reload()
      await tick(form(owner, 'Approve D3'), 'approve')
      await submit(owner, 'Approve D3')
      await expect(owner.getByText(/D3 approved, awaiting send evidence/)).toBeVisible()
      await open(owner, 'Record actual send or discrepancy')
      const sent = form(owner, 'Record evidence')
      await select(sent, 'operation', 'sent')
      for (const version of [after, revisedAnnex])
        await sent.locator('input[value="' + version + '"]').check()
      // The form records whole seconds. Ensure both submissions follow the D3 timestamp.
      const approvedSecond = Math.floor(Date.now() / 1000)
      await expect.poll(() => Math.floor(Date.now() / 1000)).toBeGreaterThan(approvedSecond)
      const when = new Date().toISOString().slice(0, 19)
      await fill(sent, {
        recipients: 'c@example.test',
        channel: 'Email',
        sentAt: when,
        reason: 'Synthetic handoff',
      })
      await button(owner, 'Record evidence').click()
      await expect(sent.getByText('Not changed')).toBeVisible()
      await expect(owner.getByText(/Actual dispatch recorded/)).toHaveCount(0)
      await owner.reload()
      await open(owner, 'Record actual send or discrepancy')
      await select(sent, 'operation', 'sent')
      await fill(sent, {
        recipients: 'b@example.test',
        channel: 'Email',
        sentAt: new Date().toISOString().slice(0, 19),
        reason: 'Synthetic handoff',
      })
      for (const version of [after, revisedAnnex])
        await sent.locator('input[value="' + version + '"]').check()
      await submit(owner, 'Record evidence')
      await owner.reload()
      await expect(owner.getByText(/D3 · Actual dispatch recorded/)).toBeVisible()
      await expect(owner.getByText(/b@example.test · Negotiation/).first()).toBeVisible()
      await expect(owner.getByText(/Email .* D3 #/).first()).toBeVisible()
      await expect(owner.locator('article form')).toHaveCount(0)
      await expect(owner.getByText(/lease1.docx · v2/).first()).toBeVisible()
      await expect(owner.getByText(/annex1.docx · v2/).first()).toBeVisible()
      expect(violations, 'Content-Security-Policy violations').toEqual([])
    } finally {
      await Promise.all(contexts.map((c) => c.close()))
    }
  })
