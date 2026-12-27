import { Suspense } from 'react'
import Link from 'next/link'
import { LocalizedText } from '@/components/molecules/localized-text'
import { ReadFailure } from '@/components/organisms/read-failure'
import { AssignmentPanel } from '@/features/legal-assignments/components/assignment-panel'
import { intakeRepository } from '@/features/intake/repository'
import { workspaceRepository } from '@/features/workspaces/repository'
import { matterRepository } from '@/features/matters/repository'
import { attempt } from '@/lib/mc/errors'
import { getSession } from '@/lib/auth'
import { pageMetadata } from '@/lib/page-metadata'
import { assignmentData, assignmentMembers } from '../../assignment-data'

export const generateMetadata = pageMetadata('Legal assignment', 'Việc pháp lý')
type Props = { params: Promise<{ matterId: string; assignmentId: string }> }
export default function Page({ params }: Props) {
  return (
    <Suspense fallback={<LocalizedText en="Loading assignment…" vi="Đang tải việc…" />}>
      <Detail params={params} />
    </Suspense>
  )
}
async function Detail({ params }: Props) {
  const { matterId, assignmentId } = await params
  const base = `/matters/${encodeURIComponent(matterId)}`
  const here = base + '/legal-assignments/' + encodeURIComponent(assignmentId)
  if (!(await getSession())) return <ReadFailure kind="sign-in" retryHref={here} />
  const read = await attempt(() =>
    Promise.all([
      assignmentData(matterId),
      matterRepository.get(matterId),
      matterRepository.members(matterId),
      intakeRepository.list(matterId),
    ]),
  )
  if (!read.ok) return <ReadFailure kind={read.kind} retryHref={here} />
  const [bundle, matter, members, records] = read.value
  const workspace =
    matter.matter.callerRole === 'OWNER' && bundle.data.enabled
      ? await attempt(() => workspaceRepository.members(matter.matter.workspaceId))
      : null
  const reviewers = workspace?.ok
    ? workspace.value.items
        .filter((w) => w.status === 'ACTIVE' && !members.items.some((m) => m.userId === w.userId))
        .map((w) => ({ value: w.userId, label: w.displayName }))
    : []
  return (
    <div className="mx-auto grid w-full max-w-4xl gap-5 p-4">
      <Link href={base + '/work'} className="text-sm underline">
        <LocalizedText en="Back to work" vi="Quay lại công việc" />
      </Link>
      {bundle.mailError && <ReadFailure kind={bundle.mailError} retryHref={here} />}
      {workspace && !workspace.ok && <ReadFailure kind={workspace.kind} retryHref={here} />}
      <AssignmentPanel
        reviewers={reviewers}
        matterId={matterId}
        assignmentId={assignmentId}
        members={assignmentMembers(members.items)}
        owner={matter.matter.callerRole === 'OWNER'}
        records={records.items}
        data={bundle.data}
        sources={bundle.sources}
      />
    </div>
  )
}
