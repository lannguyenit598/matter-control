'use client'
import { LocalizedInstant } from '@/components/molecules/localized-instant'
import { Input } from '@/components/atoms/input'
import { Select } from '@/components/atoms/select'
import { Textarea } from '@/components/atoms/textarea'
import { IntentForm } from '@/components/organisms/intent-form'
import { useLocale } from '@/hooks/use-locale'
import { changeAssignment } from '../actions'
import type { Assignment, AssignmentList } from '../schemas'

export const recipientList = (value: string) =>
  value
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
// Checkbox order follows the document library. Preserve the approved envelope order for the same set.
export function orderedVersions(value: string, approved: string[]) {
  const selected = value.split(',').filter(Boolean)
  return selected.length === approved.length && approved.every((id) => selected.includes(id))
    ? [...approved]
    : selected
}
export function DispatchPanel({
  item,
  matterId,
  data,
  owner,
}: {
  item: Assignment
  matterId: string
  data: AssignmentList
  owner: boolean
}) {
  const vi = useLocale() === 'vi'
  const last = item.history.at(-1)
  const verified = item.history.findLast((r) => r.operation === 'verify')
  const check = verified?.check
  if (!last || !check || !verified) return null
  const active =
    item.authorityCurrent &&
    ['verify', 'preflight', 'approve-dispatch', 'sent', 'discrepancy'].includes(last.operation)
  const d = last.dispatch
  const closed = last.operation === 'sent' || last.operation === 'discrepancy'
  const cmd = { matterId, target: item.id, ifMatch: item.etag }
  const files = check.files.map((f) => f.after)
  const state =
    last.operation === 'sent'
      ? vi
        ? 'Đã ghi nhận gửi thực tế'
        : 'Actual dispatch recorded'
      : last.operation === 'discrepancy'
        ? vi
          ? 'Gửi sai gói, cần xử lý'
          : 'Discrepancy requires follow-up'
        : !active || !check.passed
          ? vi
            ? 'Cần kiểm lại'
            : 'Recheck required'
          : last.operation === 'approve-dispatch'
            ? vi
              ? 'D3 đã duyệt, chưa ghi nhận gửi'
              : 'D3 approved, awaiting send evidence'
            : d?.eligible
              ? vi
                ? 'Đủ điều kiện trình D3'
                : 'Eligible for D3'
              : d
                ? vi
                  ? 'Chưa đạt điều kiện D3'
                  : 'D3 blocked'
                : vi
                  ? 'Chưa kiểm trước khi gửi'
                  : 'Preflight pending'
  const label = (id: string) => {
    const f = data.sources.find((s) => s.id === id)
    return f ? f.filename + ' · v' + f.no : id
  }
  return (
    <section className="grid gap-3 rounded-lg border bg-card p-4">
      <h2 className="text-base font-semibold">D3 · {state}</h2>
      <p>{vi ? 'Chỉ ghi nhận. Hệ thống không gửi thư.' : 'Records only. No mail is sent.'}</p>
      {(d?.files ?? files).map((id) => (
        <p key={id}>
          {label(id)} · {id}
        </p>
      ))}
      {d && (
        <>
          <p>
            {d.recipients.join(', ')} · {d.purpose}
          </p>
          <p className="whitespace-pre-wrap">{d.reason || d.summary}</p>
          {closed && (
            <p>
              {d.channel} · <LocalizedInstant iso={d.sentAt} />{' '}
              {d.approvalRevision > 0 && ' · D3 #' + d.approvalRevision}
            </p>
          )}
        </>
      )}
      {data.enabled && !closed && active && check.passed && (
        <>
          <details>
            <summary>
              {vi ? 'Kiểm tra gói và tóm tắt rủi ro' : 'Check package and internal summary'}
            </summary>
            <IntentForm
              receipted
              submitLabel={vi ? 'Kiểm trước khi gửi' : 'Run preflight'}
              run={(v, key) =>
                changeAssignment({
                  ...cmd,
                  idempotencyKey: key,
                  operation: 'preflight',
                  body: {
                    files,
                    recipients: recipientList(v.recipients ?? ''),
                    purpose: v.purpose,
                    summary: v.summary,
                    visual: v.visual === 'on',
                    names: v.names === 'on',
                    annexes: v.annexes === 'on',
                    personalReviewed: v.personal === 'on',
                    manual: v.manual === 'on',
                  },
                })
              }
            >
              {() => (
                <>
                  <label>
                    {vi
                      ? 'Người nhận ngoài, cách nhau bằng dấu phẩy'
                      : 'External recipients, separated by commas'}
                    <Input required name="recipients" defaultValue={d?.recipients.join(', ')} />
                  </label>
                  <label>
                    {vi ? 'Mục đích' : 'Purpose'}
                    <Select
                      name="purpose"
                      options={[
                        { value: 'Negotiation', label: vi ? 'Đàm phán' : 'Negotiation' },
                        { value: 'Final', label: vi ? 'Bản cuối' : 'Final' },
                      ]}
                    />
                  </label>
                  <label>
                    {vi
                      ? 'Tóm tắt rủi ro nội bộ cho bộ tệp trên'
                      : 'Internal risk summary for the versions above'}
                    <Textarea required name="summary" maxLength={4000} />
                  </label>
                  {[
                    ['visual', 'All pages', 'Toàn bộ trang'],
                    ['names', 'Names and recipients', 'Tên và người nhận'],
                    ['annexes', 'All annexes', 'Đủ phụ lục'],
                    ['personal', 'Personal data reviewed', 'Đã rà dữ liệu cá nhân'],
                    [
                      'manual',
                      'Uninspected parts reviewed manually',
                      'Đã kiểm thủ công các phần chưa đọc tự động',
                    ],
                  ].map(([k, en, vn]) => (
                    <label key={k}>
                      <input name={k} type="checkbox" /> {vi ? vn : en}
                    </label>
                  ))}
                </>
              )}
            </IntentForm>
          </details>
          {d?.eligible && owner && last.operation === 'preflight' && (
            <IntentForm
              receipted
              submitLabel={vi ? 'Duyệt D3' : 'Approve D3'}
              run={(_, key) =>
                changeAssignment({
                  ...cmd,
                  idempotencyKey: key,
                  operation: 'approve-dispatch',
                  body: { purpose: d.purpose, files: d.files, recipients: d.recipients },
                })
              }
            >
              {() => (
                <label>
                  <input name="approve" required type="checkbox" />{' '}
                  {vi
                    ? 'Đã xác nhận đúng người nhận và từng phiên bản tệp'
                    : 'Confirmed exact recipients and versions'}
                </label>
              )}
            </IntentForm>
          )}
        </>
      )}
      {data.enabled && !closed && (
        <details>
          <summary>
            {vi ? 'Ghi nhận gửi thực tế hoặc sai lệch' : 'Record actual send or discrepancy'}
          </summary>
          <IntentForm
            receipted
            submitLabel={vi ? 'Lưu bằng chứng' : 'Record evidence'}
            run={(v, key) =>
              changeAssignment({
                ...cmd,
                idempotencyKey: key,
                operation: v.operation,
                body: {
                  purpose: v.purpose,
                  recipients: recipientList(v.recipients ?? ''),
                  files: orderedVersions(v.files ?? '', d?.files ?? files),
                  channel: v.channel,
                  sentAt: v.sentAt ? new Date(v.sentAt).toISOString() : '',
                  reason: v.reason,
                },
              })
            }
          >
            {() => (
              <>
                <label>
                  {vi ? 'Loại ghi nhận' : 'Record type'}
                  <Select
                    name="operation"
                    required
                    defaultValue=""
                    placeholder="—"
                    options={[
                      {
                        value: 'sent',
                        label: vi ? 'Đúng D3' : 'Matches D3',
                        disabled: !active || last.operation !== 'approve-dispatch',
                      },
                      { value: 'discrepancy', label: vi ? 'Sai lệch' : 'Discrepancy' },
                    ]}
                  />
                </label>
                <label>
                  {vi ? 'Người nhận thực tế' : 'Actual recipients'}
                  <Input required name="recipients" />
                </label>
                <label>
                  {vi ? 'Mục đích thực tế' : 'Actual purpose'}
                  <Input name="purpose" defaultValue={d?.purpose} required />
                </label>
                {data.sources.map((f) => (
                  <label key={f.id}>
                    <input type="checkbox" name="files" value={f.id} /> {label(f.id)}
                  </label>
                ))}
                <label>
                  {vi ? 'Kênh gửi thực tế' : 'Actual channel'}
                  <Input name="channel" maxLength={100} required />
                </label>
                <label>
                  {vi ? 'Thời điểm gửi' : 'Sent at'}
                  <Input required type="datetime-local" step="1" name="sentAt" />
                </label>
                <label>
                  {vi ? 'Bằng chứng và lý do' : 'Evidence and reason'}
                  <Textarea name="reason" required />
                </label>
              </>
            )}
          </IntentForm>
        </details>
      )}
    </section>
  )
}
