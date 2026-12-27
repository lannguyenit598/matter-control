import 'server-only'
import { assignmentRepository } from '@/features/legal-assignments/repository'
import { mailRepository } from '@/features/mail/repository'
import { attempt } from '@/lib/mc/errors'
import type { MatterMember } from '@/features/matters/schemas'

export function assignmentMembers(members: MatterMember[]) {
  return members
    .filter((m) => m.status === 'ACTIVE' && (m.role === 'OWNER' || m.role === 'EDITOR'))
    .map((m) => ({ value: m.userId, label: m.displayName }))
}
export async function assignmentData(matterId: string) {
  const data = await assignmentRepository.list(matterId)
  const mail = data.sources.some((s) => s.filename.toLowerCase().endsWith('.eml'))
    ? await attempt(() => mailRepository.list(matterId))
    : null
  const subjects = new Map(mail?.ok ? mail.value.items.map((m) => [m.versionId, m.subject]) : [])
  const sources = data.sources.map((s) => ({
    value: s.id,
    label: [subjects.get(s.id), s.filename, 'v' + s.no, s.id.slice(-8)].filter(Boolean).join(' · '),
  }))
  return { data, sources, mailError: mail && !mail.ok ? mail.kind : null }
}
