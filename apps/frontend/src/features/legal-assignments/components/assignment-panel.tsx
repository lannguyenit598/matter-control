'use client'
import Link from 'next/link'
import { useState } from 'react'
import { Input } from '@/components/atoms/input'
import { Button } from '@/components/atoms/button'
import { Select } from '@/components/atoms/select'
import { LocalizedInstant } from '@/components/molecules/localized-instant'
import { IntentForm } from '@/components/organisms/intent-form'
import { useLocale } from '@/hooks/use-locale'
import { changeAssignment } from '../actions'
import type { Assignment, AssignmentList, IntakeSource, Option } from '../schemas'
import { RevisionChecks } from './revision-checks'
import { DispatchPanel } from './dispatch-panel'
import { NextStep } from './next-step'
import { DecisionPanel } from './decision-panel'
import { ReviewPanel } from './review-panel'
import { IssueRegister } from './issue-register'
import { BriefForm, BriefSummary } from './brief-form'

type Props = {
  reviewers?: Option[]
  matterId: string
  data: AssignmentList
  members: Option[]
  sources: Option[]
  records: IntakeSource[]
  owner: boolean
  assignmentId?: string
}
function plan(v: Record<string, string>, i: number) {
  const date = v['due' + i]
  return {
    title: v['title' + i],
    owner: v['owner' + i],
    dueAt: date ? new Date(date).toISOString() : '',
  }
}

function PlanFields({
  members,
  index,
  current,
}: {
  members: Option[]
  index: number
  current?: Assignment['plan']
}) {
  const vi = useLocale() === 'vi'
  return (
    <fieldset className="grid gap-2 sm:grid-cols-3">
      <legend className="font-medium">
        {vi ? 'Việc' : 'Assignment'} {index + 1}
      </legend>
      <label>
        {vi ? 'Tên việc' : 'Title'}
        <Input name={'title' + index} defaultValue={current?.title} required maxLength={300} />
      </label>
      <label>
        {vi ? 'Phụ trách' : 'Assignee'}
        <Select
          name={'owner' + index}
          required
          defaultValue={current?.owner ?? ''}
          placeholder="—"
          options={members}
        />
      </label>
      <label>
        {vi ? 'Hạn mới (giờ địa phương)' : 'Deadline (local time)'}
        <Input type="datetime-local" required name={'due' + index} />
      </label>
    </fieldset>
  )
}
function Split({
  record,
  matterId,
  members,
}: {
  record: IntakeSource
  matterId: string
  members: Option[]
}) {
  const [count, setCount] = useState(2)
  const vi = useLocale() === 'vi'
  return (
    <details className="rounded-lg border bg-card p-3">
      <summary className="cursor-pointer font-medium">
        {vi ? 'Tách yêu cầu' : 'Split request'} · {record.title}
      </summary>
      <p className="my-2 whitespace-pre-wrap">{record.requestText}</p>
      <IntentForm
        receipted
        submitLabel={vi ? 'Tạo việc pháp lý' : 'Create assignments'}
        run={(v, key) =>
          changeAssignment({
            matterId,
            target: record.id,
            idempotencyKey: key,
            ifMatch: record.etag,
            operation: 'split',
            body: { assignments: Array.from({ length: count }, (_, i) => plan(v, i)) },
          })
        }
      >
        {() => (
          <>
            {Array.from({ length: count }, (_, i) => (
              <PlanFields key={i} members={members} index={i} />
            ))}
            <div className="flex gap-2">
              <Button
                type="button"
                variant="outline"
                disabled={count >= 30}
                onClick={() => setCount(count + 1)}
              >
                {vi ? 'Thêm việc' : 'Add assignment'}
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={count <= 1}
                onClick={() => setCount(count - 1)}
              >
                {vi ? 'Bỏ dòng cuối' : 'Remove last row'}
              </Button>
            </div>
          </>
        )}
      </IntentForm>
    </details>
  )
}

export function AssignmentPanel(props: Props) {
  const { matterId, members, data: raw, records, assignmentId, sources, owner } = props
  const closed = ['sent', 'discrepancy'].includes(
    raw.items.find((i) => i.id === assignmentId)?.history.at(-1)?.operation ?? '',
  )
  const data = closed ? { ...raw, enabled: false } : raw
  const vi = useLocale() === 'vi'
  const name = (id: string) => members.find((m) => m.value === id)?.label ?? (id || '—')
  const item = data.items.find((a) => a.id === assignmentId)
  if (!assignmentId)
    return (
      <div className="grid gap-3">
        {data.enabled &&
          records
            .filter((r) => r.status === 'PENDING')
            .map((r) => <Split key={r.id} record={r} matterId={matterId} members={members} />)}
        {!data.items.length && (
          <p>
            {vi
              ? 'Chưa có việc pháp lý. Ghi nhận yêu cầu và tệp gốc ở mục Yêu cầu đến.'
              : 'No assignments yet. Record a request with its original files under Intake.'}
          </p>
        )}
        {data.items.map((a) => (
          <Link
            className="grid gap-1 rounded-lg border bg-card p-3 hover:bg-accent"
            key={a.id}
            href={`/matters/${matterId}/legal-assignments/${a.id}`}
          >
            <strong>{a.plan.title}</strong>
            <span>
              {records.find((r) => r.id === a.intakeId)?.title} · {name(a.plan.owner)} ·{' '}
              <LocalizedInstant iso={a.plan.dueAt} />
            </span>
            <span>
              {a.approved ? (vi ? 'D1 đã duyệt' : 'D1 approved') : vi ? 'Chờ D1' : 'D1 pending'}
            </span>
          </Link>
        ))}
      </div>
    )
  const source = records.find((r) => r.id === item?.intakeId)
  if (!item || !source)
    return (
      <p role="alert">
        {vi
          ? 'Không tìm thấy việc hoặc bạn đã mất quyền truy cập.'
          : 'Assignment unavailable or access lost.'}
      </p>
    )
  const cmd = { matterId, target: item.id, ifMatch: item.etag }
  return (
    <article key={item.revision} className="grid gap-5 text-sm">
      <header>
        <h1 className="text-xl font-semibold">{item.plan.title}</h1>
        <p>
          {name(item.plan.owner)} · <LocalizedInstant iso={item.plan.dueAt} /> ·{' '}
          {item.approved ? (vi ? 'D1 đã duyệt' : 'D1 approved') : vi ? 'Chờ D1' : 'D1 pending'}
        </p>
      </header>
      <NextStep item={item} members={members} />
      <section className="grid gap-2 rounded-lg border bg-card p-4">
        <h2 className="font-semibold">{source.title}</h2>
        <p>
          {source.requester} · <LocalizedInstant iso={source.receivedAt} />
        </p>
        <p className="whitespace-pre-wrap">{source.requestText}</p>
        {source.attachments?.map((id) => (
          <span key={id}>{sources.find((s) => s.value === id)?.label ?? id}</span>
        ))}
      </section>
      {!raw.enabled && (
        <p>{vi ? 'Đang tắt thử nghiệm. Chỉ đọc lịch sử.' : 'Pilot disabled. Read-only history.'}</p>
      )}
      {data.enabled && (
        <details>
          <summary>{vi ? 'Đổi người phụ trách hoặc hạn' : 'Edit assignment or deadline'}</summary>
          <IntentForm
            receipted
            submitLabel={vi ? 'Cập nhật và yêu cầu duyệt lại' : 'Update and require reapproval'}
            run={(v, key) =>
              changeAssignment({ ...cmd, idempotencyKey: key, operation: 'plan', body: plan(v, 0) })
            }
          >
            {() => <PlanFields members={members} index={0} current={item.plan} />}
          </IntentForm>
        </details>
      )}
      <div className="grid gap-3 sm:grid-cols-2">
        {(['D1', 'D2'] as const).map((gate) => {
          const current = gate === 'D1' ? item.d1 : item.d2
          return (
            <section className="rounded-lg border bg-card p-3" key={gate}>
              <h2 className="font-medium">
                {gate} · {name(current)}
              </h2>
              {data.enabled && owner && (
                <details>
                  <summary>{vi ? 'Chỉ định hoặc thu hồi' : 'Appoint or revoke'}</summary>
                  <IntentForm
                    receipted
                    submitLabel={vi ? 'Lưu ủy quyền' : 'Save appointment'}
                    run={(v, key) =>
                      changeAssignment({
                        ...cmd,
                        idempotencyKey: key,
                        operation: 'appoint',
                        body: { gate, delegate: v.delegate ?? '', reason: v.reason },
                      })
                    }
                  >
                    {() => (
                      <>
                        <label>
                          {vi ? 'Người duyệt' : 'Approver'}
                          <Select
                            name="delegate"
                            defaultValue={current}
                            options={[{ value: '', label: vi ? 'Thu hồi' : 'Revoke' }, ...members]}
                          />
                        </label>
                        <label>
                          {vi ? 'Lý do' : 'Reason'}
                          <Input name="reason" required maxLength={1000} />
                        </label>
                      </>
                    )}
                  </IntentForm>
                </details>
              )}
            </section>
          )
        })}
      </div>
      <section className="grid gap-4 rounded-lg border bg-card p-4">
        <h2 className="text-base font-semibold">
          {vi ? 'Bản giao việc trung lập' : 'Neutral brief'}
        </h2>
        {item.brief && <BriefSummary brief={item.brief} sources={sources} />}
        {data.enabled && item.brief && !item.approved && data.actor === item.d1 && (
          <IntentForm
            receipted
            submitLabel={vi ? 'Duyệt D1 cho phiên bản này' : 'Approve this revision at D1'}
            run={(_, key) =>
              changeAssignment({ ...cmd, idempotencyKey: key, operation: 'approve', body: {} })
            }
          >
            {() => (
              <label>
                <input type="checkbox" required name="reviewed" />{' '}
                {vi
                  ? 'Đã kiểm tra nội dung và phiên bản tệp'
                  : 'I checked this brief and its exact files'}
              </label>
            )}
          </IntentForm>
        )}
        {data.enabled && (
          <details>
            <summary className="cursor-pointer font-medium">
              {vi ? 'Soạn phiên bản mới' : 'Prepare a new revision'}
            </summary>
            <BriefForm matterId={matterId} sources={sources} source={source} item={item} />
          </details>
        )}
      </section>
      <ReviewPanel
        item={item}
        owner={owner}
        enabled={data.enabled}
        matterId={matterId}
        reviewers={props.reviewers ?? []}
      />
      <IssueRegister
        item={item}
        matterId={matterId}
        members={members}
        sources={sources}
        enabled={data.enabled}
      />
      <DecisionPanel
        key={item.etag}
        item={item}
        matterId={matterId}
        enabled={data.enabled && data.actor === item.d2}
      />
      <RevisionChecks item={item} matterId={matterId} members={members} data={data} />
      <DispatchPanel item={item} matterId={matterId} data={data} owner={owner} />
      <details>
        <summary>
          {vi ? 'Lịch sử' : 'History'} ({item.history.length})
        </summary>
        {item.history
          .slice()
          .reverse()
          .map((r) => (
            <div key={r.revision} className="border-b py-3">
              <p>
                #{r.revision} · {r.operation} · {name(r.actor)} · <LocalizedInstant iso={r.at} />
              </p>
              <p>
                {r.plan.title} · {name(r.plan.owner)} · <LocalizedInstant iso={r.plan.dueAt} />
              </p>
              {r.gate && (
                <p>
                  {r.gate} · {name(r.delegate)} · {r.reason}
                </p>
              )}
              {r.review && (
                <p>
                  {r.review.status} · {r.review.reason} · {r.review.reviewer}
                </p>
              )}
              {r.check && (
                <p>
                  {r.check.report.reason} · {r.check.files.map((f) => f.after).join(' · ')}
                </p>
              )}
              {r.dispatch && (
                <p>
                  {r.dispatch.recipients.join(', ')} · {r.dispatch.purpose} ·{' '}
                  {r.dispatch.files.join(' · ')} · {r.dispatch.summary} · {r.dispatch.reason}
                  {r.dispatch.channel && (
                    <>
                      {' '}
                      · {r.dispatch.channel} · <LocalizedInstant iso={r.dispatch.sentAt} />
                    </>
                  )}
                  {r.dispatch.approvalRevision > 0 && ' · D3 #' + r.dispatch.approvalRevision}
                </p>
              )}
              {r.decisions?.map((d) => (
                <p key={d.issueId}>
                  D2 · {d.issueId} · {d.choice} · {d.terms} · {d.reason} · {d.alternatives} ·{' '}
                  {d.conditions} · {d.locations.join(' · ')}
                </p>
              ))}
              {r.issue && (
                <p>
                  #{r.issue.number} · {r.issue.class} · {r.issue.treatment} ·{' '}
                  {r.issue.source.citation} {r.issue.source.level} · {r.issue.answer}
                </p>
              )}
              {r.briefRevision > 0 && (
                <p>
                  D1 · {vi ? 'Bản giao việc' : 'Brief'} #{r.briefRevision} ·{' '}
                  {vi ? 'Ủy quyền' : 'Appointment'} #{r.appointmentRevision}
                </p>
              )}
              {r.brief && <BriefSummary brief={r.brief} sources={sources} />}
            </div>
          ))}
      </details>
    </article>
  )
}
