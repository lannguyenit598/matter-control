'use client'
import { useLocale } from '@/hooks/use-locale'
import type { Assignment, Option } from '../schemas'

export function resumeStep(a: Assignment, vi: boolean) {
  const last = a.history.at(-1)
  const row = (number: number, actor: string, en: string, vn: string, detail = '') => ({
    number,
    actor,
    detail,
    label: vi ? vn : en,
  })
  if (last?.operation === 'sent')
    return row(
      7,
      last.actor,
      'First send recorded',
      'Đã ghi nhận lần gửi đầu tiên',
      last.dispatch?.reason,
    )
  if (last?.operation === 'discrepancy')
    return row(
      7,
      a.plan.owner,
      'Follow up on the discrepancy',
      'Xử lý sai lệch khi gửi',
      last.dispatch?.reason,
    )
  if (!a.brief)
    return row(1, a.plan.owner, 'Prepare a neutral brief', 'Soạn bản giao việc trung lập')
  if (!a.approved)
    return row(
      1,
      a.d1 || a.plan.owner,
      'Confirm D1 authority and approve the brief',
      'Kiểm tra ủy quyền và duyệt D1',
    )
  if (!a.issues.length)
    return row(
      2,
      a.plan.owner,
      'Record affected clauses and issues',
      'Ghi vấn đề và vị trí chịu ảnh hưởng',
    )
  if (
    !a.review ||
    a.review.status === 'exposed' ||
    a.review.status === 'revoke' ||
    (a.review.status === 'grant' && !a.review.current)
  )
    return row(3, 'OWNER', 'Appoint an independent reviewer', 'Chỉ định người rà độc lập')
  if (a.review.status === 'grant')
    return row(3, a.review.reviewer, 'Await independent review', 'Chờ người rà độc lập nộp kết quả')
  if (a.review.status === 'submit')
    return row(3, a.plan.owner, 'Compare the two assessments', 'Đối chiếu hai nhận định')
  const blocked = a.issues.find((i) => i.blocked)
  if (blocked) {
    const missing = blocked.locations.find((l) => l.missingOwner)
    return row(
      2,
      missing?.missingOwner || a.plan.owner,
      'Resolve blocking issue',
      'Xử lý vấn đề còn chặn',
      [blocked.number, missing?.reference, blocked.escalation.text, blocked.source.level]
        .filter(Boolean)
        .join(' · '),
    )
  }
  if (!a.authorityCurrent)
    return row(
      4,
      'OWNER',
      'Revalidate appointments and dependent checks',
      'Kiểm lại ủy quyền và các lượt kiểm liên quan',
    )
  if (last?.operation === 'approve-dispatch')
    return row(
      7,
      a.plan.owner,
      'Record actual sending separately',
      'Ghi nhận riêng việc gửi thực tế',
    )
  if (last?.operation === 'preflight')
    return last.dispatch?.eligible
      ? row(6, 'OWNER', 'Approve the exact package at D3', 'Duyệt đúng gói tại D3')
      : row(6, a.plan.owner, 'Resolve preflight warnings', 'Xử lý cảnh báo trước khi gửi')
  if (last?.operation === 'verify' && last.check?.passed)
    return row(
      6,
      a.plan.owner,
      'Prepare the risk summary and preflight',
      'Soạn tóm tắt rủi ro và kiểm trước khi gửi',
    )
  if (last?.operation === 'verify' && last.check) {
    const report = last.check.report
    const missing = report.locations?.find((l) => !l.passed)
    const editor =
      last.check.files.find((f) => f.before === missing?.version)?.editor ??
      last.check.files[0]?.editor
    return row(
      5,
      report.escalationOwner || editor || a.plan.owner,
      'Correct and recheck the revision',
      'Sửa và kiểm lại phiên bản',
      [missing?.reference, report.reason, report.dueDate].filter(Boolean).join(' · '),
    )
  }
  if (last?.operation === 'inspect')
    return row(5, '', 'Independent verification of each change', 'Người khác kiểm từng thay đổi')
  if (
    last?.operation === 'decide' &&
    !last.decisions?.some((d) => d.choice === 'DEFER' || d.choice === 'ESCALATE')
  )
    return row(
      5,
      a.plan.owner,
      'Upload and compare revised versions',
      'Tải lên và đối chiếu bản sửa',
    )
  return row(4, a.d2 || 'OWNER', 'Review decisions at D2', 'Rà quyết định tại D2')
}
export function NextStep({ item, members }: { item: Assignment; members: Option[] }) {
  const vi = useLocale() === 'vi'
  const step = resumeStep(item, vi)
  return (
    <section className="grid gap-1 rounded-lg border bg-muted p-3">
      <h2 className="font-semibold">
        {vi ? 'Bước' : 'Step'} {step.number} · {step.label}
      </h2>
      {step.actor && <p>{members.find((m) => m.value === step.actor)?.label ?? step.actor}</p>}
      {step.detail && <p>{step.detail}</p>}
    </section>
  )
}
