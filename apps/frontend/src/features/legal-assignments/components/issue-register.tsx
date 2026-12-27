'use client'
import { useState } from 'react'
import { Input } from '@/components/atoms/input'
import { Select } from '@/components/atoms/select'
import { Button } from '@/components/atoms/button'
import { IntentForm } from '@/components/organisms/intent-form'
import { useLocale } from '@/hooks/use-locale'
import { changeAssignment } from '../actions'
import type { Issue, Assignment, Option } from '../schemas'

type Props = {
  item: Assignment
  matterId: string
  members: Option[]
  sources: Option[]
  enabled: boolean
}
const baseFields = [
  ['number', 'Number', 'Số'],
  ['cluster', 'Cluster', 'Nhóm'],
  ['step', 'Transaction step', 'Bước giao dịch'],
  ['evidence', 'Milestone and evidence', 'Mốc và bằng chứng'],
  ['consequence', 'Consequence', 'Hệ quả'],
  ['treatment', 'Proposed treatment', 'Đề xuất xử lý'],
  ['question', 'Decision question', 'Câu hỏi cần quyết định'],
  ['desired', 'A · Desired wording', 'A · Câu chữ mong muốn'],
  ['minimum', 'A · Minimum terms', 'A · Mức tối thiểu'],
  ['alternative', 'A · Conditional alternative', 'A · Phương án có điều kiện'],
] as const
const legalFields = [
  ['citation', 'Citation', 'Trích dẫn'],
  ['provision', 'Provision', 'Điều khoản'],
  ['access', 'Access location', 'Nơi tra cứu'],
  ['accessDate', 'Access date', 'Ngày tra cứu'],
  ['applicability', 'Applicability on reference date', 'Hiệu lực tại ngày tham chiếu'],
  ['transition', 'Amendments and transition', 'Sửa đổi và chuyển tiếp'],
  ['confidence', 'Confidence', 'Độ tin cậy'],
] as const
const questionFields = [
  ['number', 'Question ID', 'Mã câu hỏi'],
  ['text', 'Open question', 'Câu hỏi còn mở'],
  ['recipient', 'Recipient', 'Người nhận'],
  ['dueDate', 'Due date', 'Hạn trả lời'],
  ['impact', 'Impact', 'Ảnh hưởng'],
] as const
export function issuePayload(v: Record<string, string>, count: number) {
  return {
    id: v.id ?? '',
    ...Object.fromEntries(baseFields.map(([k]) => [k, v[k] ?? ''])),
    class: v.class,
    substantive: v.substantive === 'on',
    dependsOn: v.dependsOn ?? '',
    commercialReason: v.role ? '' : (v.commercialReason ?? ''),
    locations: Array.from({ length: count }, (_, i) => ({
      version: v['version' + i] ?? '',
      reference: v['reference' + i] ?? '',
      missingOwner: v['missing' + i] ?? '',
    })),
    source: {
      role: v.role ?? '',
      level: v.role ? (v.level === 'S1' ? 'S1' : 'S0') : '',
      ...Object.fromEntries(legalFields.map(([k]) => [k, v.role ? (v[k] ?? '') : ''])),
    },
    escalation: {
      kind: v.kind ?? '',
      ...Object.fromEntries(questionFields.map(([k]) => [k, v.kind ? (v['q' + k] ?? '') : ''])),
    },
  }
}
function IssueForm({ props, previous: p }: { props: Props; previous?: Issue }) {
  const { item, matterId, members, sources } = props
  const [count, setCount] = useState(p?.locations.length ?? 1)
  const vi = useLocale() === 'vi'
  const files = sources.filter(
    (o) => item.brief?.main === o.value || item.brief?.annexes.includes(o.value),
  )
  const choices = (entries: string[]) => entries.map((value) => ({ value, label: value }))
  return (
    <details className="my-3">
      <summary className="cursor-pointer font-medium">
        {p
          ? vi
            ? 'Sửa và kiểm lại nguồn'
            : 'Revise and recheck source'
          : vi
            ? 'Thêm vấn đề'
            : 'Add an issue'}
      </summary>
      <IntentForm
        receipted
        submitLabel={vi ? 'Ghi vấn đề' : 'Record issue'}
        run={(v, key) =>
          changeAssignment({
            matterId,
            target: item.id,
            ifMatch: item.etag,
            idempotencyKey: key,
            operation: 'issue',
            body: issuePayload(v, count),
          })
        }
      >
        {() => (
          <>
            <input type="hidden" name="id" value={p?.id ?? ''} />
            <div className="grid gap-3 sm:grid-cols-2">
              <label>
                {vi ? 'Phân loại' : 'Classification'}
                <Select
                  name="class"
                  required
                  defaultValue={p?.class ?? ''}
                  placeholder="—"
                  options={choices(['A', 'B', 'C'])}
                />
              </label>
              <label>
                {vi ? 'Phụ thuộc' : 'Prerequisite'}
                <Select
                  name="dependsOn"
                  defaultValue={p?.dependsOn ?? ''}
                  options={[
                    { value: '', label: '—' },
                    ...item.issues
                      .filter((i) => i.id !== p?.id)
                      .map((i) => ({ value: i.id, label: i.number })),
                  ]}
                />
              </label>
              {baseFields.map(([k, en, vn], i) => (
                <label key={k}>
                  {vi ? vn : en}
                  <Input required={i < 7} name={k} defaultValue={p?.[k]} />
                </label>
              ))}
            </div>
            <label>
              <input type="checkbox" name="substantive" defaultChecked={p?.substantive} />{' '}
              {vi
                ? 'Thay đổi nghĩa vụ, hạn hoặc thủ tục'
                : 'Changes obligations, deadlines or procedure'}
            </label>
            {Array.from({ length: count }, (_, i) => (
              <fieldset className="grid gap-2 sm:grid-cols-3" key={i}>
                <legend>
                  {vi ? 'Vị trí' : 'Location'} {i + 1}
                </legend>
                <label>
                  {vi ? 'Phiên bản' : 'Version'}
                  <Select
                    name={'version' + i}
                    defaultValue={p?.locations[i]?.version ?? ''}
                    options={[{ value: '', label: vi ? 'Thiếu tệp' : 'Missing file' }, ...files]}
                  />
                </label>
                <label>
                  {vi ? 'Điều, mục, dòng' : 'Clause or row'}
                  <Input
                    name={'reference' + i}
                    required
                    defaultValue={p?.locations[i]?.reference}
                  />
                </label>
                <label>
                  {vi ? 'Người bổ sung tệp thiếu' : 'Missing file owner'}
                  <Select
                    name={'missing' + i}
                    defaultValue={p?.locations[i]?.missingOwner ?? ''}
                    options={[{ value: '', label: '—' }, ...members]}
                  />
                </label>
              </fieldset>
            ))}
            <div className="flex gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => setCount(count + 1)}
                disabled={count >= 100}
              >
                {vi ? 'Thêm vị trí' : 'Add location'}
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={() => setCount(count - 1)}
                disabled={count === 1}
              >
                {vi ? 'Bỏ vị trí cuối' : 'Remove last location'}
              </Button>
            </div>
            <fieldset className="grid gap-3 sm:grid-cols-2">
              <legend>{vi ? 'Cơ sở đề xuất' : 'Basis'}</legend>
              <label>
                {vi ? 'Loại nguồn' : 'Authority type'}
                <Select
                  name="role"
                  defaultValue={p?.source.role ?? ''}
                  options={[
                    { value: '', label: vi ? 'Thương mại' : 'Commercial' },
                    ...choices(['PRIMARY', 'SUPPORTING']),
                  ]}
                />
              </label>
              <label>
                {vi ? 'Lý do thương mại' : 'Commercial rationale'}
                <Input name="commercialReason" defaultValue={p?.commercialReason} />
              </label>
              <label>
                {vi ? 'Đã xem văn bản' : 'Text examination'}
                <Select
                  name="level"
                  defaultValue={p?.source.level === 'S1' ? 'S1' : 'S0'}
                  options={choices(['S0', 'S1'])}
                />
              </label>
              {legalFields.map(([k, en, vn]) => (
                <label key={k}>
                  {vi ? vn : en}
                  <Input
                    type={k === 'accessDate' ? 'date' : 'text'}
                    name={k}
                    defaultValue={p?.source[k]}
                  />
                </label>
              ))}
            </fieldset>
            <fieldset className="grid gap-3 sm:grid-cols-2">
              <legend>{vi ? 'Câu hỏi chờ trả lời' : 'Open question'}</legend>
              <label>
                {vi ? 'Loại câu hỏi' : 'Question type'}
                <Select
                  name="kind"
                  defaultValue={p?.escalation.kind ?? ''}
                  options={[{ value: '', label: '—' }, ...choices(['FACT', 'MANAGEMENT'])]}
                />
              </label>
              {questionFields.map(([k, en, vn]) => (
                <label key={k}>
                  {vi ? vn : en}
                  <Input
                    name={'q' + k}
                    type={k === 'dueDate' ? 'date' : 'text'}
                    defaultValue={p?.escalation[k]}
                  />
                </label>
              ))}
            </fieldset>
          </>
        )}
      </IntentForm>
    </details>
  )
}
export function IssueRegister(props: Props) {
  const { item, matterId, sources, members } = props
  const vi = useLocale() === 'vi'
  const write = props.enabled && item.approved
  const cmd = { matterId, target: item.id, ifMatch: item.etag }
  return (
    <section className="grid gap-3">
      <h2 className="text-base font-semibold">
        {vi ? 'Sổ vấn đề' : 'Issue register'} ({item.issues.length})
      </h2>
      {!item.approved && (
        <p>
          {vi
            ? 'Cần duyệt D1 trước khi ghi vấn đề.'
            : 'D1 approval required before recording issues.'}
        </p>
      )}
      {item.reviewClassification && (
        <p role="status">
          {vi
            ? 'Nhiều vấn đề loại A. Hãy rà lại phân loại.'
            : 'Consider reviewing the high proportion of A issues.'}
        </p>
      )}
      {item.issues.map((i) => (
        <article
          id={'issue-' + i.id}
          key={i.id}
          className="grid gap-2 rounded-lg border bg-card p-4"
        >
          <h3 className="font-semibold">
            {i.number} · {i.class} · {i.cluster} · {i.question}
          </h3>
          {i.blocked && <strong>{vi ? 'Chưa đủ điều kiện gửi' : 'Dispatch blocked'}</strong>}
          <p>
            {i.step} · {i.evidence}
          </p>
          <p>
            {i.consequence} · {i.treatment}
          </p>
          {i.class === 'A' && (
            <p>
              {i.desired} · {i.minimum} · {i.alternative}
            </p>
          )}
          {i.dependsOn && (
            <a className="underline" href={'#issue-' + i.dependsOn}>
              {vi ? 'Phụ thuộc' : 'Prerequisite'}{' '}
              {item.issues.find((x) => x.id === i.dependsOn)?.number}
            </a>
          )}
          {i.locations.map((l, n) => (
            <p key={n}>
              {l.reference} ·{' '}
              {l.version
                ? (sources.find((s) => s.value === l.version)?.label ?? l.version)
                : (vi ? 'Thiếu tệp · ' : 'Missing file · ') +
                  (members.find((m) => m.value === l.missingOwner)?.label ?? l.missingOwner)}
            </p>
          ))}
          <p>
            {i.commercialReason ||
              [
                i.source.role,
                i.source.level,
                i.source.citation,
                i.source.provision,
                i.source.access,
                i.source.accessDate,
                i.source.applicability,
                i.source.transition,
                i.source.confidence,
                i.confirmedBy,
                i.confirmedAt,
              ]
                .filter(Boolean)
                .join(' · ')}
          </p>
          {write && i.source.level === 'S1' && (
            <IntentForm
              receipted
              submitLabel={vi ? 'Xác nhận cá nhân S2' : 'Personally confirm S2'}
              run={(_, key) =>
                changeAssignment({
                  ...cmd,
                  idempotencyKey: key,
                  operation: 'confirm-source',
                  body: { id: i.id },
                })
              }
            >
              {() => (
                <label>
                  <input type="checkbox" required name="checked" />{' '}
                  {vi
                    ? 'Đã đối chiếu nguồn gốc và hiệu lực'
                    : 'Checked original text and applicability'}
                </label>
              )}
            </IntentForm>
          )}
          {i.escalation.number && (
            <p>
              {[
                i.escalation.number,
                i.escalation.kind,
                i.escalation.text,
                i.escalation.impact,
                i.escalation.recipient,
                i.escalation.dueDate,
                i.answer,
                i.answeredBy,
                i.answeredAt,
              ]
                .filter(Boolean)
                .join(' · ')}
            </p>
          )}
          {write && i.escalation.number && !i.answer && (
            <IntentForm
              receipted
              submitLabel={vi ? 'Ghi nhận câu trả lời' : 'Record answer'}
              run={(v, key) =>
                changeAssignment({
                  ...cmd,
                  idempotencyKey: key,
                  operation: 'answer',
                  body: { id: i.id, answer: v.answer },
                })
              }
            >
              {() => (
                <label>
                  {vi ? 'Trả lời' : 'Answer'}
                  <Input name="answer" required />
                </label>
              )}
            </IntentForm>
          )}
          {write && <IssueForm props={props} previous={i} />}
        </article>
      ))}
      {write && <IssueForm props={props} />}
    </section>
  )
}
