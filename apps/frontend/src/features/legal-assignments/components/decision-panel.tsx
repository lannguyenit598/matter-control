'use client'
import { useState } from 'react'
import { useLocale } from '@/hooks/use-locale'
import { Input } from '@/components/atoms/input'
import { Select } from '@/components/atoms/select'
import { Button } from '@/components/atoms/button'
import { IntentForm } from '@/components/organisms/intent-form'
import { changeAssignment } from '../actions'
import type { Assignment, Decision } from '../schemas'
export function orderIssues<T extends { id: string; dependsOn: string }>(items: T[]) {
  const order: T[] = []
  const seen = new Set<string>()
  function visit(item: T) {
    if (seen.has(item.id)) return
    seen.add(item.id)
    const parent = items.find((i) => i.id === item.dependsOn)
    if (parent) visit(parent)
    order.push(item)
  }
  items.forEach(visit)
  return order
}
function Opinions({ item, id }: { item: Assignment; id: string }) {
  const vi = useLocale() === 'vi'
  const match = item.review?.comparisons.find((row) => row.issueId === id)
  const finding = match && item.review?.findings[match.finding - 1]
  return (
    <div>
      {finding && (
        <p>
          {vi ? 'Người rà' : 'Reviewer'} · {finding.location} · {finding.position} ·{' '}
          {finding.reason}
        </p>
      )}
      {match && (
        <p>
          {match.kind} · {match.reason}
        </p>
      )}
      <a className="underline" href={'#issue-' + id}>
        {vi ? 'Xem vấn đề và vị trí' : 'View issue and locations'}
      </a>
    </div>
  )
}
export function DecisionPanel({
  item,
  matterId,
  enabled,
}: {
  item: Assignment
  matterId: string
  enabled: boolean
}) {
  const vi = useLocale() === 'vi'
  const [preview, setPreview] = useState<{ rows: Decision[]; etag: string } | null>(null)
  if (!item.approved || item.review?.status !== 'compare') return null
  const issues = orderIssues(item.issues)
  const labels: Record<string, string> = {
    DEFER: 'Hoãn',
    KEEP: 'Giữ nguyên',
    REVISE: 'Sửa',
    ADD: 'Thêm',
    REMOVE: 'Bỏ',
    REJECT: 'Bác đề xuất',
    ESCALATE: 'Xin ý kiến',
  }
  return (
    <section className="grid gap-3 rounded-lg border bg-card p-4">
      <h2 className="text-base font-semibold">
        D2 · {vi ? 'Quyết định theo vấn đề' : 'Issue decisions'}
      </h2>
      {!enabled ? (
        <p>
          {vi
            ? 'Chỉ người được ủy quyền D2 có thể xác nhận.'
            : 'Only the D2 appointee can confirm.'}
        </p>
      ) : (
        <>
          <form
            hidden={!!preview}
            onSubmit={(event) => {
              event.preventDefault()
              const data = new FormData(event.currentTarget)
              const field = (n: string) => String(data.get(n) ?? '').trim()
              setPreview({
                etag: item.etag,
                rows: issues.map((i) => ({
                  issueId: i.id,
                  issueRevision: i.revision,
                  choice: field('choice' + i.id),
                  terms: field('terms' + i.id),
                  reason: field('reason' + i.id),
                  alternatives: field('alternatives' + i.id),
                  conditions: field('conditions' + i.id),
                  locations: i.locations.map((l) => l.reference),
                })),
              })
            }}
          >
            {issues.map((i) => (
              <fieldset key={i.id} className="mb-4 grid gap-2 sm:grid-cols-2">
                <legend>
                  {i.number} · {i.class} · {i.question}
                </legend>
                <p>
                  {i.treatment} · {i.locations.map((l) => l.reference).join(' · ')}
                </p>
                <Opinions item={item} id={i.id} />
                <label>
                  {vi ? 'Lựa chọn' : 'Choice'}
                  <Select
                    name={'choice' + i.id}
                    defaultValue="DEFER"
                    options={Object.entries(labels).map(([value, label]) => ({
                      value,
                      label: vi ? label : value,
                    }))}
                  />
                </label>
                <label>
                  {vi ? 'Điều khoản cuối' : 'Final terms'}
                  <Input name={'terms' + i.id} />
                </label>
                <label>
                  {vi ? 'Lý do, kể cả khi hoãn' : 'Reason, including deferral'}
                  <Input name={'reason' + i.id} required />
                </label>
                <label>
                  {vi ? 'Phương án loại' : 'Alternatives declined'}
                  <Input name={'alternatives' + i.id} />
                </label>
                <label>
                  {vi ? 'Điều kiện' : 'Conditions'}
                  <Input name={'conditions' + i.id} />
                </label>
              </fieldset>
            ))}
            <Button type="submit">{vi ? 'Xem trước lô D2' : 'Preview D2 set'}</Button>
          </form>
          {preview && (
            <>
              {(['A', 'other', 'deferred'] as const).map((group) => {
                const rows = preview.rows.filter((d, n) =>
                  group === 'deferred'
                    ? d.choice === 'DEFER'
                    : d.choice !== 'DEFER' && (issues[n]?.class === 'A') === (group === 'A'),
                )
                if (!rows.length) return null
                const heading =
                  group === 'A'
                    ? vi
                      ? 'Tóm tắt quyết định A'
                      : 'A decision recap'
                    : group === 'other'
                      ? vi
                        ? 'Quyết định B và C'
                        : 'B and C decisions'
                      : vi
                        ? 'Hoãn, chưa quyết định'
                        : 'Deferred without a decision'
                return (
                  <section key={group}>
                    <h3 className="font-semibold">
                      {heading} ({rows.length})
                    </h3>
                    <ol>
                      {rows.map((d) => {
                        const issue = issues.find((i) => i.id === d.issueId)
                        return (
                          <li key={d.issueId} className="border-b py-2">
                            <strong>
                              {issue?.number} · {issue?.class} · {vi ? labels[d.choice] : d.choice}
                            </strong>
                            <p>
                              {issue?.treatment} · {d.locations.join(' · ')}
                            </p>
                            <Opinions item={item} id={d.issueId} />
                            <p>
                              {[d.terms, d.reason, d.alternatives, d.conditions]
                                .filter(Boolean)
                                .join(' · ')}
                            </p>
                          </li>
                        )
                      })}
                    </ol>
                  </section>
                )
              })}
              <Button type="button" variant="outline" onClick={() => setPreview(null)}>
                {vi ? 'Sửa lựa chọn' : 'Edit choices'}
              </Button>
              {preview.rows.every((row) => row.choice === 'DEFER') ? (
                <p role="status">
                  {vi
                    ? 'Chọn ít nhất một vấn đề để quyết định.'
                    : 'Select at least one issue to decide.'}
                </p>
              ) : (
                <IntentForm
                  receipted
                  submitLabel={vi ? 'Xác nhận cả lô D2' : 'Confirm D2 set'}
                  run={(_, key) =>
                    changeAssignment({
                      matterId,
                      target: item.id,
                      idempotencyKey: key,
                      ifMatch: preview.etag,
                      operation: 'decide',
                      body: { rows: preview.rows },
                    })
                  }
                >
                  {() => (
                    <label>
                      <input name="confirm" type="checkbox" required />{' '}
                      {vi
                        ? 'Đã rà từng vị trí và ngoại lệ'
                        : 'Checked every location and exception'}
                    </label>
                  )}
                </IntentForm>
              )}
            </>
          )}
        </>
      )}
    </section>
  )
}
