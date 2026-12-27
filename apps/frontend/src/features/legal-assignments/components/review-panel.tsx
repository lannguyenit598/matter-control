'use client'
import { useState } from 'react'
import { Input } from '@/components/atoms/input'
import { Select } from '@/components/atoms/select'
import { IntentForm } from '@/components/organisms/intent-form'
import { useLocale } from '@/hooks/use-locale'
import { changeAssignment } from '../actions'
import type { Assignment, Option } from '../schemas'

export function ReviewPanel({
  item,
  matterId,
  owner,
  enabled,
  reviewers,
}: {
  item: Assignment
  matterId: string
  owner: boolean
  enabled: boolean
  reviewers: Option[]
}) {
  const vi = useLocale() === 'vi'
  const p = item.review
  const [matches, setMatches] = useState<Record<number, string>>({})
  const unmatched = item.issues.filter((issue) => !Object.values(matches).includes(issue.id))
  const cmd = { matterId, target: item.id, ifMatch: item.etag }
  return (
    <section className="grid gap-3 rounded-lg border bg-card p-4">
      <h2 className="text-base font-semibold">{vi ? 'Rà độc lập' : 'Independent review'}</h2>
      {p && (
        <p>
          {reviewers.find((r) => r.value === p.reviewer)?.label ?? p.reviewer} · {p.status} ·{' '}
          {p.reason}
        </p>
      )}
      {enabled && owner && item.approved && (
        <details>
          <summary>{vi ? 'Cấp gói rà mới' : 'Grant a new review'}</summary>
          <IntentForm
            receipted
            submitLabel={vi ? 'Cấp quyền theo gói' : 'Grant package access'}
            run={(v, key) =>
              changeAssignment({
                ...cmd,
                idempotencyKey: key,
                operation: 'grant',
                body: {
                  reviewer: v.reviewer,
                  neutral: v.neutral === 'on',
                  independent: v.independent === 'on',
                  reason: v.reason,
                },
              })
            }
          >
            {() => (
              <>
                <label>
                  {vi
                    ? 'Thành viên Workspace ngoài Matter'
                    : 'Workspace member outside this Matter'}
                  <Select
                    name="reviewer"
                    required
                    placeholder="—"
                    defaultValue=""
                    options={reviewers}
                  />
                </label>
                <label>
                  {vi ? 'Lý do' : 'Reason'}
                  <Input name="reason" required />
                </label>
                <label>
                  <input type="checkbox" name="neutral" required />{' '}
                  {vi
                    ? 'Đã kiểm tra bản giao việc, bản gốc và phụ lục không chứa đề xuất nội bộ.'
                    : 'I checked that the brief, originals and annexes contain no internal positions.'}
                </label>
                <label>
                  <input type="checkbox" name="independent" required />{' '}
                  {vi
                    ? 'Đã xác minh người rà chưa xem bản nháp.'
                    : 'I verified no previous draft exposure.'}
                </label>
              </>
            )}
          </IntentForm>
        </details>
      )}
      {p?.status === 'grant' && (
        <>
          {p.current && enabled ? (
            <p className="break-all">/review-packages/{p.id}</p>
          ) : (
            <p>{vi ? 'Quyền đã hết hiệu lực' : 'Grant inactive'}</p>
          )}
          {enabled && owner && (
            <IntentForm
              receipted
              submitLabel={vi ? 'Thu hồi' : 'Revoke'}
              run={(v, key) =>
                changeAssignment({
                  ...cmd,
                  idempotencyKey: key,
                  operation: 'revoke',
                  body: { reason: v.reason },
                })
              }
            >
              {() => (
                <label>
                  {vi ? 'Lý do thu hồi' : 'Revocation reason'}
                  <Input name="reason" required />
                </label>
              )}
            </IntentForm>
          )}
        </>
      )}
      {p?.findings.map((f, i) => (
        <p key={i}>
          #{i + 1} · {f.location} · {f.position} · {f.reason}
        </p>
      ))}
      {enabled && item.approved && p?.status === 'submit' && (
        <IntentForm
          receipted
          submitLabel={vi ? 'Lưu đối chiếu' : 'Record comparison'}
          run={(v, key) => {
            const rows = p.findings.map((_, i) => ({
              finding: i + 1,
              issueId: v['issue' + i] ?? '',
              kind: v['kind' + i],
              reason: v['why' + i],
              rechecked: false,
            }))
            for (const issue of item.issues)
              if (!rows.some((row) => row.issueId === issue.id))
                rows.push({
                  finding: 0,
                  kind: 'AUTHOR_ONLY',
                  rechecked: v['recheck' + issue.id] === 'on',
                  issueId: issue.id,
                  reason: v['author' + issue.id] ?? '',
                })
            return changeAssignment({
              ...cmd,
              idempotencyKey: key,
              operation: 'compare',
              body: { rows },
            })
          }}
        >
          {() => (
            <>
              <p>
                {vi
                  ? 'Nếu chỉ người rà nêu, hãy thêm vấn đề mới vào sổ bên dưới trước khi đối chiếu. Mỗi phát hiện cần một vấn đề riêng.'
                  : 'Register reviewer-only findings below before comparing. Link each finding to a distinct issue.'}
              </p>
              {p.findings.map((_, i) => (
                <fieldset className="grid gap-2" key={i}>
                  <legend>#{i + 1}</legend>
                  <label>
                    {vi ? 'Vấn đề tương ứng' : 'Matching issue'}
                    <Select
                      name={'issue' + i}
                      required
                      placeholder="—"
                      defaultValue=""
                      onChange={(event) => {
                        const value = event.target.value
                        setMatches((old) => ({ ...old, [i]: value }))
                      }}
                      options={[
                        ...item.issues.map((x) => ({
                          value: x.id,
                          label: x.number + ' · ' + x.question,
                        })),
                      ]}
                    />
                  </label>
                  <label>
                    {vi ? 'Kết quả' : 'Outcome'}
                    <Select
                      name={'kind' + i}
                      required
                      placeholder="—"
                      defaultValue=""
                      options={[
                        { value: 'AGREE', label: vi ? 'Đồng ý' : 'Agree' },
                        { value: 'DISAGREE', label: vi ? 'Khác ý' : 'Disagree' },
                        { value: 'REVIEWER_ONLY', label: vi ? 'Chỉ người rà' : 'Reviewer only' },
                      ]}
                    />
                  </label>
                  <label>
                    {vi ? 'Lý do' : 'Reason'}
                    <Input name={'why' + i} required />
                  </label>
                </fieldset>
              ))}
              {unmatched.map((i) => (
                <fieldset key={i.id}>
                  <legend>
                    {i.number} · {i.question}
                  </legend>
                  <label>
                    <input type="checkbox" name={'recheck' + i.id} required />{' '}
                    {vi
                      ? 'Đã kiểm lại ý kiến chỉ người soạn nêu'
                      : 'Rechecked this author-only issue'}
                  </label>
                  <label>
                    {vi ? 'Kết quả kiểm lại' : 'Recheck rationale'}
                    <Input name={'author' + i.id} required />
                  </label>
                </fieldset>
              ))}
            </>
          )}
        </IntentForm>
      )}
      {p?.comparisons.map((c, i) => (
        <p key={i}>
          {c.kind} · {item.issues.find((x) => x.id === c.issueId)?.number} · {c.reason}
        </p>
      ))}
    </section>
  )
}
