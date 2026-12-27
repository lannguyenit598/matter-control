'use client'
import { Input } from '@/components/atoms/input'
import { Select } from '@/components/atoms/select'
import { IntentForm } from '@/components/organisms/intent-form'
import { useLocale } from '@/hooks/use-locale'
import type { Assignment, AssignmentList, Option } from '../schemas'
import { changeAssignment } from '../actions'

export const changedParagraphs = (files: { after: string; differences: string[] | null }[]) =>
  files.flatMap((f) => (f.differences ?? []).map((paragraph) => ({ file: f.after, paragraph })))
export function RevisionChecks({
  item,
  matterId,
  members,
  data,
}: {
  item: Assignment
  matterId: string
  members: Option[]
  data: AssignmentList
}) {
  const vi = useLocale() === 'vi'
  const last = item.history.at(-1)
  if (!item.approved || !item.brief || !item.history.some((r) => r.operation === 'decide'))
    return null
  const originals = [item.brief.main, ...item.brief.annexes]
  const cmd = { matterId, target: item.id, ifMatch: item.etag }
  const source = (id: string) => data.sources.find((s) => s.id === id)
  const label = (id: string) => {
    const f = source(id)
    return f ? f.filename + ' · v' + f.no : id
  }
  const check = item.history.findLast((r) => r.check)?.check
  const changes = changedParagraphs(check?.files ?? [])
  const self = check?.files.some((f) => f.editor === data.actor)
  const closed = ['sent', 'discrepancy'].includes(last?.operation ?? '')
  return (
    <section className="grid gap-3 rounded-lg border bg-card p-4">
      <h2 className="text-base font-semibold">{vi ? 'Kiểm tra bản sửa' : 'Revision check'}</h2>
      {data.enabled && !closed && (
        <details>
          <summary>
            {vi
              ? 'Chọn phiên bản Word và người thực sửa'
              : 'Select Word versions and actual editors'}
          </summary>
          <IntentForm
            receipted
            submitLabel={vi ? 'Đối chiếu các tệp' : 'Inspect files'}
            run={(v, key) =>
              changeAssignment({
                ...cmd,
                idempotencyKey: key,
                operation: 'inspect',
                body: {
                  files: originals.map((before, n) => ({
                    before,
                    after: v['after' + n],
                    editor: v['editor' + n],
                  })),
                },
              })
            }
          >
            {() => (
              <>
                {originals.map((id, n) => (
                  <fieldset key={id} className="grid gap-2 sm:grid-cols-2">
                    <legend>{label(id)}</legend>
                    <label>
                      {vi ? 'Bản cần kiểm' : 'Version to check'}
                      <Select
                        name={'after' + n}
                        placeholder="—"
                        required
                        defaultValue=""
                        options={data.sources
                          .filter(
                            (f) =>
                              f.documentId === source(id)?.documentId &&
                              f.no >= (source(id)?.no ?? 1),
                          )
                          .map((f) => ({ value: f.id, label: label(f.id) }))}
                      />
                    </label>
                    <label>
                      {vi ? 'Người thực sửa' : 'Actual editor'}
                      <Select
                        name={'editor' + n}
                        options={members}
                        required
                        defaultValue=""
                        placeholder="—"
                      />
                    </label>
                  </fieldset>
                ))}
              </>
            )}
          </IntentForm>
        </details>
      )}
      {check && (
        <>
          <p>
            D2 #{check.decisionRevision} · {vi ? 'Số lần trả lại' : 'Failed rounds'}{' '}
            {check.failures} · {check.report.reason}
          </p>
          {check.files.map((f) => (
            <div key={f.after} className="rounded border p-2">
              <p>
                {label(f.before)} → {label(f.after)} ·{' '}
                {members.find((m) => m.value === f.editor)?.label ?? f.editor}
              </p>
              <p>
                {f.unreadable
                  ? vi
                    ? 'Không đọc được tệp. Cần kiểm tra lại DOCX.'
                    : 'Unreadable. Check the DOCX file.'
                  : f.tracked
                    ? vi
                      ? 'Có dấu sửa Word'
                      : 'Tracked changes found'
                    : vi
                      ? 'Không thấy dấu sửa Word'
                      : 'No tracked changes found'}
              </p>
              {(['internal', 'unresolved', 'personal', 'warnings', 'uninspected'] as const).map(
                (k) =>
                  f[k]?.length ? (
                    <p key={k}>
                      {k} · {f[k].join(', ')}
                    </p>
                  ) : null,
              )}
            </div>
          ))}
          {last?.operation === 'inspect' && self && (
            <p>
              {vi
                ? 'Đang chờ người khác kiểm. Người sửa không thể tự kiểm.'
                : 'Waiting for another checker. Editors cannot verify their own changes.'}
            </p>
          )}
          {last?.operation === 'inspect' && !self && data.enabled && (
            <IntentForm
              receipted
              submitLabel={vi ? 'Ghi kết quả kiểm' : 'Record verification'}
              run={(v, key) =>
                changeAssignment({
                  ...cmd,
                  idempotencyKey: key,
                  operation: 'verify',
                  body: {
                    rendered: v.rendered === 'on',
                    reason: v.reason ?? '',
                    escalationOwner: v.escalationOwner ?? '',
                    dueDate: v.dueDate ?? '',
                    locations: check.required.map((l, n) => ({
                      ...l,
                      passed: v['location' + n] === 'on',
                    })),
                    changes: changes.map((d, n) => ({
                      ...d,
                      issueId: v['issue' + n] ?? '',
                      formattingReason: v['format' + n] ?? '',
                    })),
                  },
                })
              }
            >
              {() => (
                <>
                  {check.required.map((l, n) => (
                    <label key={n}>
                      <input type="checkbox" name={'location' + n} />{' '}
                      {item.issues.find((i) => i.id === l.issueId)?.number} · {label(l.version)} ·{' '}
                      {l.reference}
                    </label>
                  ))}
                  {changes.map((d, n) => (
                    <fieldset key={n} className="grid gap-2 sm:grid-cols-2">
                      <legend>
                        {label(d.file)} · {d.paragraph}
                      </legend>
                      <label>
                        {vi ? 'Quyết định liên quan' : 'Linked decision'}
                        <Select
                          name={'issue' + n}
                          defaultValue=""
                          options={[
                            { value: '', label: '—' },
                            ...item.issues.map((i) => ({
                              value: i.id,
                              label: i.number + ' · ' + i.question,
                            })),
                          ]}
                        />
                      </label>
                      <label>
                        {vi ? 'Lý do nếu chỉ đổi định dạng' : 'Reason if formatting only'}
                        <Input name={'format' + n} />
                      </label>
                    </fieldset>
                  ))}
                  <label>
                    <input type="checkbox" name="rendered" />{' '}
                    {vi
                      ? 'Đã kiểm toàn bộ trang và từng thay đổi so với D2'
                      : 'Checked every rendered page and each change against D2'}
                  </label>
                  <label>
                    {vi
                      ? 'Nội dung cần sửa lại nếu chưa đạt'
                      : 'Rework reason if verification fails'}
                    <Input name="reason" />
                  </label>
                  {check.failures > 0 && (
                    <>
                      <label>
                        {vi ? 'Người xử lý nếu lỗi lần hai' : 'Escalate repeat failure to'}
                        <Select
                          name="escalationOwner"
                          options={members}
                          placeholder="—"
                          defaultValue=""
                        />
                      </label>
                      <label>
                        {vi ? 'Thời hạn' : 'Due date'}
                        <Input type="date" name="dueDate" />
                      </label>
                    </>
                  )}
                </>
              )}
            </IntentForm>
          )}
        </>
      )}
    </section>
  )
}
