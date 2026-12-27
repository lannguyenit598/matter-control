'use client'
import { useEffect, useState, useRef } from 'react'
import { useLocale } from '@/hooks/use-locale'
import { Button } from '@/components/atoms/button'
import { Input } from '@/components/atoms/input'
import { Textarea } from '@/components/atoms/textarea'
import { IntentForm } from '@/components/organisms/intent-form'
import { loadReview, submitReviewAction } from '../actions'
import type { PackageView } from '../schemas'

export function Reviewer({ id }: { id: string }) {
  const vi = useLocale() === 'vi'
  const [view, setView] = useState<PackageView | null>()
  const [count, setCount] = useState(1)
  const [done, setDone] = useState(false)
  const closed = useRef(false)
  useEffect(() => {
    let active = true
    let inFlight = false
    async function refresh() {
      if (inFlight || closed.current) return
      inFlight = true
      const next = await loadReview(id).catch(() => null)
      inFlight = false
      if (active && !closed.current) {
        if (!next) closed.current = true
        setView(next)
      }
    }
    void refresh()
    const timer = window.setInterval(refresh, 10000)
    window.addEventListener('focus', refresh)
    return () => {
      active = false
      window.clearInterval(timer)
      window.removeEventListener('focus', refresh)
    }
  }, [id])
  if (done)
    return (
      <p role="status">
        {vi ? 'Đã ghi nhận và đóng gói rà.' : 'Response recorded. Review closed.'}
      </p>
    )
  if (view === undefined) return <p>{vi ? 'Đang kiểm tra quyền…' : 'Checking access…'}</p>
  if (!view) return <p role="alert">{vi ? 'Không thể truy cập gói rà.' : 'Review unavailable.'}</p>
  const b = view.data.brief
  async function submit(v: Record<string, string>, key: string, exposed: boolean) {
    const body = exposed
      ? { reason: v.reason }
      : {
          independent: v.independent === 'on',
          findings: Array.from({ length: count }, (_, i) => ({
            location: v['location' + i],
            position: v['position' + i],
            reason: v['reason' + i],
          })),
        }
    const res = await submitReviewAction({
      id,
      key,
      etag: view?.etag,
      operation: exposed ? 'exposed' : 'submit',
      body,
    })
    if (res.ok || ['not-found', 'forbidden', 'unauthenticated'].includes(res.kind)) {
      closed.current = true
      setView(null)
      setDone(res.ok)
    }
    return res
  }
  return (
    <>
      <h1 className="text-xl font-semibold">{vi ? 'Rà độc lập' : 'Independent review'}</h1>
      <section className="grid gap-2 rounded-lg border bg-card p-4">
        <h2 className="font-semibold">
          {b.purpose} · {b.side}
        </h2>
        <p>
          {b.recipient} · {b.tierReason} · {b.referenceDate}
        </p>
        <p>{b.questions}</p>
        <p>{b.deliverables}</p>
        <p>
          {vi ? 'Loại trừ' : 'Exclusions'} · {b.exclusions}
        </p>
        <p>
          {vi ? 'Chỉ rà thủ công' : 'Manual review only'} · NDA {b.nda} · {b.suspiciousLocation}
        </p>
        {b.known.map((k, i) => (
          <p key={i}>
            {k.text} · {k.source}
          </p>
        ))}
        {b.missing.map((q, i) => (
          <p key={i}>
            {q.text} · {q.impact} · {q.respondent}
          </p>
        ))}
        {view.data.files.map((f) => (
          <a
            key={f.id}
            className="underline"
            download
            href={'/api/review-packages/' + id + '/files/' + f.id}
          >
            {f.filename}
          </a>
        ))}
      </section>
      <IntentForm
        receipted
        submitLabel={vi ? 'Nộp và đóng lượt rà' : 'Submit and close review'}
        run={(v, k) => submit(v, k, false)}
      >
        {() => (
          <>
            {Array.from({ length: count }, (_, i) => (
              <fieldset className="grid gap-2" key={i}>
                <legend>#{i + 1}</legend>
                <label>
                  {vi ? 'Vị trí' : 'Location'}
                  <Input name={'location' + i} required />
                </label>
                <label>
                  {vi ? 'Nhận định' : 'Position'}
                  <Textarea required name={'position' + i} />
                </label>
                <label>
                  {vi ? 'Cơ sở' : 'Rationale'}
                  <Textarea required name={'reason' + i} />
                </label>
              </fieldset>
            ))}
            <Button
              type="button"
              variant="outline"
              disabled={count >= 100}
              onClick={() => setCount(count + 1)}
            >
              {vi ? 'Thêm nhận định' : 'Add finding'}
            </Button>
            <label>
              <input name="independent" type="checkbox" required />{' '}
              {vi
                ? 'Tôi chưa tiếp cận bản nháp hay đề xuất của người soạn.'
                : 'I have not seen the author’s draft or proposals.'}
            </label>
          </>
        )}
      </IntentForm>
      <details>
        <summary>{vi ? 'Báo mất tính độc lập' : 'Report exposure'}</summary>
        <IntentForm
          receipted
          submitLabel={vi ? 'Báo và đóng lượt rà' : 'Report and close review'}
          run={(v, k) => submit(v, k, true)}
        >
          {() => (
            <label>
              {vi ? 'Lý do' : 'Reason'}
              <Textarea required name="reason" />
            </label>
          )}
        </IntentForm>
      </details>
    </>
  )
}
