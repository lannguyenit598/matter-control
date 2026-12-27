import { it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { AssignmentPanel } from './assignment-panel'
import { issuePayload } from './issue-register'
import { assignmentList } from '../schemas'
vi.mock('../actions', () => ({ changeAssignment: vi.fn() }))
vi.mock('next/navigation', () => ({ useRouter: () => ({ refresh: vi.fn() }) }))
vi.mock('@/hooks/use-locale', () => ({ useLocale: () => 'en' }))
import { priorities } from './brief-form'
it('highlights five in staff order and keeps the full questionnaire', () => {
  const questions = Array.from({ length: 7 }, (_, i) => ({
    text: String(i),
    impact: 'rent',
    respondent: 'client',
  }))
  expect(priorities(questions).map((q) => q.text)).toEqual(['0', '1', '2', '3', '4'])
  expect(questions).toHaveLength(7)
})

const id = '018e8846-caee-7c9a-90ce-9a07251b66e1'
const other = '018e8846-caee-7c9a-90ce-9a07251b66e2'
const dueAt = '2026-10-01T00:00:00Z'
const records = [
  {
    id,
    title: 'Lease request',
    requestText: 'Check handover',
    requester: 'Client',
    receivedAt: dueAt,
    attachments: [id],
    status: 'CONVERTED',
    etag: '"intake"',
  },
]
const props = {
  matterId: other,
  owner: true,
  records,
  members: [
    { value: id, label: 'Editor' },
    { value: other, label: 'Owner' },
  ],
  sources: [{ value: id, label: 'Lease.docx' }],
}
const brief = {
  purpose: 'Review',
  side: 'Tenant',
  recipient: 'Client',
  tierReason: 'Standard',
  questions: 'When?',
  referenceDate: '2026-06-01',
  exclusions: 'Tax',
  deliverables: 'Lease memo',
  suspiciousLocation: '',
  companyPermission: 'UNKNOWN',
  nda: 'NO',
  neutral: true,
  original: id,
  main: id,
  annexes: [],
  known: [{ text: 'Lease', source: 'Document', confirmed: true }],
  missing: Array.from({ length: 7 }, (_, i) => ({
    text: 'Ask ' + (i + 1),
    impact: 'Rent',
    respondent: 'Client',
  })),
}
const initial = {
  id,
  intakeId: id,
  splitId: other,
  plan: { title: 'Lease', owner: id, dueAt },
  d1: id,
  d2: other,
  approved: false,
  authorityCurrent: true,
  reviewClassification: false,
  issues: [],
  review: null,
  history: [],
  revision: 3,
  etag: '"rev3"',
  brief,
}
function list(item: object) {
  return assignmentList.parse({
    enabled: true,
    actor: other,
    sources: [{ id, documentId: other, no: 1, filename: 'Lease.docx' }],
    items: [item],
  })
}

it('links the consumed intake and separates D1 and D2, reapproval and lost access', () => {
  const data = list(initial)
  const view = render(<AssignmentPanel {...props} data={data} />)
  expect(screen.getByRole('link')).toHaveAttribute(
    'href',
    '/matters/' + other + '/legal-assignments/' + id,
  )
  expect(screen.queryByText(/Split request/)).toBeNull()
  view.rerender(<AssignmentPanel {...props} assignmentId={id} data={data} />)
  expect(view.container.querySelectorAll('select[name=delegate]')).toHaveLength(2)
  expect(view.container.querySelectorAll('dl dt')).toHaveLength(11)
  expect(screen.getByText('Tenant')).toBeVisible()
  expect(screen.getByText(/Ask 5/)).toBeVisible()
  expect(screen.getByText(/Ask 6/)).not.toBeVisible()
  fireEvent.click(screen.getByText('Remaining questions'))
  expect(screen.getByText(/Ask 7/)).toBeVisible()
  const changed = list({ ...initial, revision: 4, brief: { ...brief, side: 'Landlord' } })
  view.rerender(<AssignmentPanel {...props} owner={false} assignmentId={id} data={changed} />)
  expect(screen.getByText('Landlord')).toBeVisible()
  expect(screen.queryByText('Tenant')).toBeNull()
  expect(screen.getByText(/D1 pending/)).toBeVisible()
  expect(view.container.querySelector('select[name=delegate]')).toBeNull()
  view.rerender(<AssignmentPanel {...props} records={[]} assignmentId={id} data={changed} />)
  expect(screen.getByRole('alert')).toHaveTextContent('access lost')
  expect(view.container.querySelector('form')).toBeNull()
})

it('ties both positions to the clause and missing annex and discards a stale preview', () => {
  const issue = {
    ...issuePayload(
      {
        id,
        class: 'B',
        number: '2.1',
        treatment: 'Edit rent',
        question: 'Date?',
        reference0: 'Clause 5',
        version0: id,
        reference1: 'Annex 2 row 4',
        missing1: id,
      },
      2,
    ),
    revision: 3,
    briefRevision: 2,
    blocked: true,
    confirmedBy: '',
    confirmedAt: '',
    answer: '',
    answeredBy: '',
    answeredAt: '',
  }
  const review = {
    id,
    reviewer: id,
    status: 'compare',
    reason: 'Independent',
    current: false,
    findings: [{ location: 'Clause 5', position: 'Check dates', reason: 'Late handover' }],
    comparisons: [
      { kind: 'DISAGREE', issueId: id, finding: 1, reason: 'D2 required', rechecked: false },
    ],
  }
  const current = { ...initial, approved: true, issues: [issue], review }
  const view = render(<AssignmentPanel {...props} data={list(current)} assignmentId={id} />)
  const link = screen.getByText('View issue and locations')
  expect(link).toHaveAttribute('href', '#issue-' + id)
  const target = document.getElementById('issue-' + id)
  expect(target).toHaveTextContent('Annex 2 row 4 · Missing file · Editor')
  expect(target).toHaveTextContent('Clause 5 · Lease.docx')
  const reason = view.container.querySelector('input[name="reason' + id + '"]')
  fireEvent.change(reason!, { target: { value: 'Await annex' } })
  fireEvent.click(screen.getByText('Preview D2 set'))
  expect(screen.getByText(/Await annex/)).toBeVisible()
  expect(screen.getByText(/Deferred without a decision/)).toBeVisible()
  expect(screen.queryByText('Confirm D2 set')).toBeNull()
  expect(screen.getByText(/DEFER/, { selector: 'strong' })).toBeVisible()
  expect(
    screen.getAllByText(/Reviewer · Clause 5 · Check dates/).some((n) => n.closest('li')),
  ).toBe(true)
  view.rerender(
    <AssignmentPanel {...props} data={list({ ...current, etag: '"new"' })} assignmentId={id} />,
  )
  expect(screen.queryByText('Confirm D2 set')).toBeNull()
  expect(screen.getByText('Preview D2 set')).toBeVisible()
})
