import { LocalizedText } from '@/components/molecules/localized-text'
import Link from 'next/link'
import { ChevronDown, Rows2, Rows3 } from 'lucide-react'
import { Suspense } from 'react'

import { Skeleton } from '@/components/atoms/skeleton'
import { buttonVariants } from '@/components/atoms/button'
import { PageHeader } from '@/components/molecules/page-header'
import { ReadFailure } from '@/components/organisms/read-failure'
import { matterRepository } from '@/features/matters/repository'
import { CreateRequirementForm } from '@/features/requirements/components/create-requirement-form'
import { CreateActionForm } from '@/features/work/components/create-action-form'
import { WorkFilters } from '@/features/work/components/work-filters'
import { SavedViews } from '@/features/work/components/saved-views'
import { ApplyPlaybook } from '@/features/playbooks/components/apply-playbook'
import { playbookRevisionOptions } from '@/features/playbooks/components/options'
import { assignmentData, assignmentMembers } from '../assignment-data'
import { AssignmentPanel } from '@/features/legal-assignments/components/assignment-panel'
import { IntakePanel } from '@/features/intake/components/intake-panel'
import { intakeRepository } from '@/features/intake/repository'
import { GuidancePanel } from '@/features/guidance/components/guidance-panel'
import { guidanceRepository } from '@/features/guidance/repository'
import { WorkGrid } from '@/features/work/components/work-grid'
import { AddWorkDialog } from '@/features/work/components/add-work-dialog'
import { workRepository } from '@/features/work/repository'
import { gridQuerySchema } from '@/features/work/schemas'
import { getSession } from '@/lib/auth'
import { attempt } from '@/lib/mc/errors'
import { pageMetadata } from '@/lib/page-metadata'

export const generateMetadata = pageMetadata('Work', 'Công việc')

export default function WorkPage({ params, searchParams }: PageProps<'/matters/[matterId]/work'>) {
  return (
    <Suspense fallback={<Skeleton className="h-96 w-full" />}>
      <Work params={params} searchParams={searchParams} />
    </Suspense>
  )
}

async function Work({
  params,
  searchParams,
}: Pick<PageProps<'/matters/[matterId]/work'>, 'params' | 'searchParams'>) {
  const { matterId } = await params
  const raw = await searchParams
  const first = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v)
  // URL input is untrusted: invalid values fall back to "no filter" instead of erroring.
  const query = gridQuerySchema.parse({
    kind: first(raw.kind) || undefined,
    execution: first(raw.execution) || undefined,
    dependency: first(raw.dependency) || undefined,
    timing: first(raw.timing) || undefined,
    attention: first(raw.attention) || undefined,
    owner: first(raw.owner) || undefined,
    workstream: first(raw.workstream) || undefined,
    q: first(raw.q) || undefined,
    sort: first(raw.sort) || undefined,
    desc: first(raw.desc) || undefined,
    cursor: first(raw.cursor) || undefined,
  })
  const density = first(raw.density) === 'compact' ? 'compact' : 'comfortable'
  const base = `/matters/${matterId}/work`
  const here = (() => {
    const p = new URLSearchParams()
    for (const [k, v] of Object.entries(raw)) {
      const value = first(v)
      if (value) p.set(k, value)
    }
    const s = p.toString()
    return s ? `${base}?${s}` : base
  })()
  if (!(await getSession())) return <ReadFailure kind="sign-in" retryHref={here} />

  const read = await attempt(async () => {
    const [matter, members, workstreams, list, views] = await Promise.all([
      matterRepository.get(matterId),
      matterRepository.members(matterId),
      workRepository.workstreams(matterId),
      workRepository.list(matterId, query),
      // The caller's own private views (RLF-04). A read failure here must not hide the grid.
      attempt(() => workRepository.savedViews(matterId)),
    ])
    const playbookOptions =
      matter.matter.callerRole === 'OWNER'
        ? await attempt(() => playbookRevisionOptions(matter.matter.workspaceId)).then((r) =>
            r.ok ? r.value : [],
          )
        : []
    // Intake and guidance are matter-scoped reads; a failure must not hide the grid.
    const [intake, assignments] = await Promise.all([
      attempt(() => intakeRepository.list(matterId)),
      matter.matter.callerRole === 'OWNER' || matter.matter.callerRole === 'EDITOR'
        ? attempt(() => assignmentData(matterId))
        : null,
    ])
    const guidance = await attempt(() => guidanceRepository.list(matterId)).then((r) =>
      r.ok ? r.value.items : [],
    )
    return {
      matter: matter.matter,
      members: members.items,
      workstreams: workstreams.items,
      views: views.ok ? views.value.items : [],
      playbookOptions,
      intake,
      assignments,
      guidance,
      ...list,
    }
  })
  if (!read.ok) return <ReadFailure kind={read.kind} retryHref={here} subject="matter" />
  const {
    matter,
    members,
    workstreams,
    page,
    asOf,
    views,
    playbookOptions,
    intake,
    assignments,
    guidance,
  } = read.value
  const canEdit = matter.callerRole === 'OWNER' || matter.callerRole === 'EDITOR'

  const withParam = (patch: Record<string, string | undefined>) => {
    const p = new URLSearchParams()
    for (const [k, v] of Object.entries(raw)) {
      const value = first(v)
      if (value) p.set(k, value)
    }
    for (const [k, v] of Object.entries(patch)) {
      if (v === undefined) p.delete(k)
      else p.set(k, v)
    }
    const s = p.toString()
    return s ? `${base}?${s}` : base
  }
  const filtered = Boolean(
    query.kind ||
    query.execution ||
    query.dependency ||
    query.timing ||
    query.attention ||
    query.owner ||
    query.workstream ||
    query.q,
  )

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={matter.title}
        description={asOf ? `Work items, read at ${asOf}` : 'Work items'}
        actions={
          canEdit && (
            <AddWorkDialog
              actionForm={<CreateActionForm matterId={matterId} />}
              requirementForm={<CreateRequirementForm matterId={matterId} />}
            />
          )
        }
      />
      <WorkFilters
        key={here}
        basePath={base}
        query={query}
        workstreams={workstreams}
        members={members}
        density={density}
      />
      <SavedViews
        matterId={matterId}
        views={views}
        current={query}
        basePath={base}
        canSave={canEdit}
      />
      <Disclosure id="intake" title={<LocalizedText en="Intake" vi="Yêu cầu đến" />}>
        {assignments?.ok && assignments.value.mailError && (
          <ReadFailure kind={assignments.value.mailError} retryHref={here} />
        )}
        {intake.ok ? (
          <IntakePanel
            assignments={
              assignments?.ok
                ? assignments.value.data.items.map((a) => ({
                    id: a.id,
                    intakeId: a.intakeId,
                    title: a.plan.title,
                  }))
                : []
            }
            matterId={matterId}
            sources={
              assignments?.ok && assignments.value.data.enabled ? assignments.value.sources : []
            }
            records={intake.value.items}
            members={members.map((m) => ({ value: m.userId, label: m.displayName }))}
            canTriage={canEdit}
          />
        ) : (
          <ReadFailure kind={intake.kind} retryHref={here} />
        )}
      </Disclosure>
      {assignments && !assignments.ok && <ReadFailure kind={assignments.kind} retryHref={here} />}
      {assignments?.ok &&
        intake.ok &&
        (assignments.value.data.enabled || assignments.value.data.items.length > 0) && (
          <Disclosure
            id="legal-assignments"
            title={<LocalizedText en="Legal assignments" vi="Việc pháp lý" />}
          >
            <AssignmentPanel
              matterId={matterId}
              members={assignmentMembers(members)}
              data={assignments.value.data}
              sources={assignments.value.sources}
              owner={matter.callerRole === 'OWNER'}
              records={intake.value.items}
            />
          </Disclosure>
        )}
      <Disclosure id="guidance" title={<LocalizedText en="Guidance" vi="Hướng dẫn" />}>
        <GuidancePanel
          matterId={matterId}
          docs={guidance}
          canDraft={canEdit}
          canPublish={matter.callerRole === 'OWNER'}
        />
      </Disclosure>
      {matter.callerRole === 'OWNER' && playbookOptions.length > 0 && (
        <Disclosure
          id="apply-playbook"
          title={<LocalizedText en="Apply playbook" vi="Áp dụng playbook" />}
        >
          <ApplyPlaybook
            matterId={matterId}
            options={playbookOptions}
            members={members.map((m) => ({ id: m.userId, label: m.displayName }))}
          />
        </Disclosure>
      )}
      <div
        className="flex flex-wrap items-center gap-2 text-xs"
        role="group"
        aria-labelledby="work-density-label"
      >
        <span id="work-density-label" className="text-muted-foreground">
          <LocalizedText en="Density:" vi="Mật độ:" />
        </span>
        <div className="inline-flex items-center gap-1 rounded-lg bg-muted p-1">
          {(['comfortable', 'compact'] as const).map((d) => (
            <Link
              key={d}
              href={withParam({ density: d === 'comfortable' ? undefined : d })}
              scroll={false}
              aria-current={density === d ? 'true' : undefined}
              className={buttonVariants({
                variant: density === d ? 'outline' : 'ghost',
                size: 'sm',
              })}
            >
              {d === 'comfortable' ? <Rows2 aria-hidden /> : <Rows3 aria-hidden />}
              {d === 'comfortable' ? (
                <LocalizedText en="Comfortable" vi="Thoáng" />
              ) : (
                <LocalizedText en="Compact" vi="Gọn" />
              )}
            </Link>
          ))}
        </div>
      </div>
      <WorkGrid
        matterId={matterId}
        items={page.items}
        total={page.page.total}
        canEdit={canEdit}
        members={members}
        workstreams={workstreams}
        here={here}
        density={density}
        filtered={filtered}
        nextHref={page.page.nextCursor ? withParam({ cursor: page.page.nextCursor }) : null}
      />
      {!canEdit && (
        <p className="text-sm text-muted-foreground">
          <LocalizedText
            en="You can read the work in this matter but not change it."
            vi="Bạn được xem nhưng không được sửa công việc trong hồ sơ này."
          />
        </p>
      )}
    </div>
  )
}

/** Secondary controls stay one deliberate step away; the content stays mounted. */
function Disclosure({
  id,
  title,
  children,
}: {
  id: string
  title: React.ReactNode
  children: React.ReactNode
}) {
  return (
    <details id={id} className="group flex flex-col gap-3 border-t pt-4">
      <summary className="control-target flex cursor-pointer list-none items-center justify-between text-lg font-semibold">
        {title}
        <ChevronDown aria-hidden className="size-4 transition-transform group-open:rotate-180" />
      </summary>
      {children}
    </details>
  )
}
