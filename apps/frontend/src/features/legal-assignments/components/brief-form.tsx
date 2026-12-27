'use client'
import { useState } from 'react'
import { Input } from '@/components/atoms/input'
import { Textarea } from '@/components/atoms/textarea'
import { Button } from '@/components/atoms/button'
import { Select } from '@/components/atoms/select'
import { IntentForm } from '@/components/organisms/intent-form'
import { useLocale } from '@/hooks/use-locale'
import { changeAssignment } from '../actions'
import type { Assignment, Brief, Option, IntakeSource } from '../schemas'

export const priorities = (questions: Brief['missing']) => questions.slice(0, 5)

const fields = [
  ['purpose', 'Purpose', 'Mục đích'],
  ['side', 'Represented side', 'Bên được đại diện'],
  ['recipient', 'Recipient', 'Người nhận'],
  [
    'tierReason',
    'Commercial contract · Reason for Standard tier',
    'Hợp đồng thương mại · Lý do chọn mức Chuẩn',
  ],
  ['questions', 'Questions to answer', 'Câu hỏi cần giải đáp'],
  ['referenceDate', 'Legal reference date', 'Ngày áp dụng pháp luật'],
  ['exclusions', 'Exclusions', 'Phạm vi loại trừ'],
  [
    'deliverables',
    'Outputs, authors, reviewers and milestones',
    'Sản phẩm, người viết, người rà và mốc bàn giao',
  ],
  [
    'suspiciousLocation',
    'Suspicious instructions and locations, if any',
    'Chỉ dẫn đáng ngờ và vị trí, nếu có',
  ],
] as const

export function BriefSummary({ brief: b, sources }: { brief: Brief; sources: Option[] }) {
  const vi = useLocale() === 'vi'
  const file = (id: string) => sources.find((s) => s.value === id)?.label ?? id
  return (
    <div className="grid gap-3 text-sm">
      <dl className="grid gap-2 sm:grid-cols-2">
        {fields.map(([key, en, vn]) => (
          <div key={key}>
            <dt className="font-medium">{vi ? vn : en}</dt>
            <dd className="wrap-anywhere whitespace-pre-wrap">{b[key] || '—'}</dd>
          </div>
        ))}
        <div>
          <dt>{vi ? 'Quyền dùng AI của công ty' : 'Company AI permission'} · NDA</dt>
          <dd>
            {b.companyPermission} · {b.nda}
          </dd>
        </div>
        <div>
          <dt>{vi ? 'Bản gốc v0.1 và bản chính' : 'Original v0.1 and main version'}</dt>
          <dd>
            {file(b.original)} · {file(b.main)}
          </dd>
        </div>
      </dl>
      {b.annexes.map((id) => (
        <p key={id}>
          {vi ? 'Phụ lục' : 'Annex'} · {file(id)}
        </p>
      ))}
      <h4 className="font-medium">{vi ? 'Thông tin đã xác nhận' : 'Confirmed facts'}</h4>
      <ul>
        {b.known.map((k, i) => (
          <li key={i}>
            {k.text} · {k.source}
          </li>
        ))}
      </ul>
      {b.missing.length > 0 && (
        <section>
          <h4 className="font-medium">
            {vi ? 'Ưu tiên làm rõ' : 'Priority questions'} ({b.missing.length})
          </h4>
          <ol className="list-decimal pl-5">
            {priorities(b.missing).map((q, i) => (
              <li key={i}>
                {q.text} · {q.impact} · {q.respondent}
              </li>
            ))}
          </ol>
          {b.missing.length > 5 && (
            <details>
              <summary>{vi ? 'Xem các câu còn lại' : 'Remaining questions'}</summary>
              {b.missing.slice(5).map((q, i) => (
                <p key={i}>
                  {q.text} · {q.impact} · {q.respondent}
                </p>
              ))}
            </details>
          )}
        </section>
      )}
    </div>
  )
}

export function BriefForm({
  matterId,
  item,
  source,
  sources,
}: {
  matterId: string
  item: Assignment
  source: IntakeSource
  sources: Option[]
}) {
  const vi = useLocale() === 'vi'
  const prior = item.history.findLast((r) => r.brief)?.brief
  const [facts, setFacts] = useState(prior?.known.length ?? 1)
  const [missing, setMissing] = useState(prior?.missing.length ?? 0)
  const originals = sources.filter((o) =>
    prior ? o.value === prior.original : source.attachments?.includes(o.value),
  )
  const options = [
    { value: 'UNKNOWN', label: vi ? 'Chưa rõ' : 'Unknown' },
    { value: 'YES', label: vi ? 'Có' : 'Yes' },
    { value: 'NO', label: vi ? 'Không' : 'No' },
  ]
  if (!originals.length)
    return (
      <p role="alert">
        {vi
          ? 'Yêu cầu gốc chưa có phiên bản hợp đồng. Chưa thể trình D1.'
          : 'No original version is attached to this request. D1 is blocked.'}
      </p>
    )
  return (
    <IntentForm
      receipted
      submitLabel={vi ? 'Lưu phiên bản để duyệt D1' : 'Save revision for D1'}
      run={(v, key) =>
        changeAssignment({
          matterId,
          target: item.id,
          ifMatch: item.etag,
          idempotencyKey: key,
          operation: 'brief',
          body: {
            ...Object.fromEntries(fields.map(([name]) => [name, v[name] ?? ''])),
            original: v.original,
            main: v.main,
            annexes: v.annexes?.split(',').filter(Boolean) ?? [],
            companyPermission: v.companyPermission,
            nda: v.nda,
            neutral: v.neutral === 'on',
            known: Array.from({ length: facts }, (_, i) => ({
              text: v['fact' + i],
              source: v['source' + i],
              confirmed: v['confirmed' + i] === 'on',
            })),
            missing: Array.from({ length: missing }, (_, i) => ({
              text: v['question' + i],
              impact: v['impact' + i],
              respondent: v['respondent' + i],
            })).filter((q) => q.text || q.impact || q.respondent),
          },
        })
      }
    >
      {() => (
        <>
          <p>
            {vi
              ? 'Chỉ xử lý thủ công. Không gửi nội dung cho AI.'
              : 'Manual review only. No content is sent to AI.'}
          </p>
          <div className="grid gap-3 sm:grid-cols-2">
            <label>
              {vi ? 'Bản gốc v0.1' : 'Original v0.1'}
              <Select
                required
                name="original"
                options={originals}
                defaultValue={prior?.original ?? ''}
                placeholder="—"
              />
            </label>
            <label>
              {vi ? 'Phiên bản chính' : 'Main version'}
              <Select
                required
                name="main"
                options={sources}
                defaultValue={prior?.main ?? ''}
                placeholder="—"
              />
            </label>
            {fields.map(([name, en, vn]) => (
              <label key={name}>
                {vi ? vn : en}
                {name === 'referenceDate' ? (
                  <Input name={name} type="date" required defaultValue={prior?.referenceDate} />
                ) : (
                  <Textarea
                    rows={2}
                    required={name !== 'suspiciousLocation'}
                    name={name}
                    defaultValue={prior?.[name]}
                    maxLength={name === 'suspiciousLocation' ? 1000 : 4000}
                  />
                )}
              </label>
            ))}
            <label>
              {vi ? 'Công ty cho phép AI' : 'Company permits AI'}
              <Select
                name="companyPermission"
                options={options}
                defaultValue={prior?.companyPermission ?? 'UNKNOWN'}
              />
            </label>
            <label>
              {vi ? 'Có ràng buộc NDA' : 'NDA restrictions apply'}
              <Select name="nda" options={options} defaultValue={prior?.nda ?? 'UNKNOWN'} />
            </label>
          </div>
          <fieldset className="grid gap-2">
            <legend>{vi ? 'Phụ lục' : 'Annexes'}</legend>
            {sources.map((s) => (
              <label key={s.value}>
                <input
                  type="checkbox"
                  name="annexes"
                  value={s.value}
                  defaultChecked={prior?.annexes.includes(s.value)}
                />{' '}
                {s.label}
              </label>
            ))}
          </fieldset>
          {Array.from({ length: facts }, (_, i) => (
            <fieldset key={i} className="grid gap-2">
              <legend>
                {vi ? 'Thông tin' : 'Fact'} {i + 1}
              </legend>
              <label>
                {vi ? 'Nội dung' : 'Statement'}
                <Input
                  required
                  name={'fact' + i}
                  defaultValue={prior?.known[i]?.text ?? (i === 0 ? source.requestText : '')}
                />
              </label>
              <label>
                {vi ? 'Nguồn' : 'Source'}
                <Input
                  required
                  name={'source' + i}
                  defaultValue={prior?.known[i]?.source ?? source.title}
                />
              </label>
              <label>
                <input required type="checkbox" name={'confirmed' + i} />{' '}
                {vi ? 'Đã đối chiếu nguồn' : 'Checked against the source'}
              </label>
            </fieldset>
          ))}
          <Button
            type="button"
            variant="outline"
            disabled={facts >= 100}
            onClick={() => setFacts(facts + 1)}
          >
            {vi ? 'Thêm thông tin' : 'Add fact'}
          </Button>
          {Array.from({ length: missing }, (_, i) => (
            <fieldset key={i} className="grid gap-2">
              <legend>
                {vi ? 'Câu hỏi ưu tiên' : 'Priority question'} {i + 1}
              </legend>
              <label>
                {vi ? 'Câu hỏi' : 'Question'}
                <Input name={'question' + i} defaultValue={prior?.missing[i]?.text} />
              </label>
              <label>
                {vi ? 'Ảnh hưởng' : 'Impact'}
                <Input name={'impact' + i} defaultValue={prior?.missing[i]?.impact} />
              </label>
              <label>
                {vi ? 'Người trả lời' : 'Respondent'}
                <Input name={'respondent' + i} defaultValue={prior?.missing[i]?.respondent} />
              </label>
            </fieldset>
          ))}
          <Button
            type="button"
            variant="outline"
            disabled={missing >= 100}
            onClick={() => setMissing(missing + 1)}
          >
            {vi ? 'Thêm câu cần làm rõ' : 'Add open question'}
          </Button>
          <label>
            <input required type="checkbox" name="neutral" />{' '}
            {vi
              ? 'Tôi xác nhận bản giao việc trung lập, không chứa đề xuất xử lý.'
              : 'I confirmed that this brief is neutral and contains no proposed positions.'}
          </label>
        </>
      )}
    </IntentForm>
  )
}
