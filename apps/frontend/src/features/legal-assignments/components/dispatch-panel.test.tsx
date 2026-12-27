import { it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { vi } from 'vitest'
import type { Assignment, AssignmentList } from '../schemas'
import { DispatchPanel, orderedVersions, recipientList } from './dispatch-panel'
it('keeps exact recipients and includes each address', () => {
  expect(recipientList('b@example.test, C@example.test')).toEqual([
    'b@example.test',
    'C@example.test',
  ])
})

vi.mock('../actions', () => ({ changeAssignment: vi.fn() }))
vi.mock('@/hooks/use-locale', () => ({ useLocale: () => 'en' }))
it('keeps the approved order for a matching file selection without replacing a changed attachment', () => {
  const approved = ['main', 'annex']
  expect(orderedVersions('annex,main', approved)).toEqual(approved)
  expect(orderedVersions('main,other', approved)).toEqual(['main', 'other'])
})
it('renders historical versions and the actual recipient independently of the current upload', () => {
  const data = {
    enabled: false,
    sources: [
      { id: 'next', filename: 'lease.docx', no: 3 },
      { id: 'old', filename: 'lease.docx', no: 2 },
    ],
  } as AssignmentList
  const verified = { operation: 'verify', check: { passed: true, files: [{ after: 'old' }] } }
  const dispatch = {
    files: ['old'],
    recipients: ['b@example.test'],
    purpose: 'Negotiation',
    channel: 'Email',
    sentAt: '2026-12-25T01:01:01Z',
    approvalRevision: 18,
    reason: 'Message reference',
    eligible: true,
  }
  const show = (operation: string, eligible = true) => {
    const item = {
      authorityCurrent: true,
      history:
        operation === 'verify'
          ? [verified]
          : [verified, { operation, dispatch: { ...dispatch, eligible } }],
    } as unknown as Assignment
    return <DispatchPanel item={item} matterId="matter" data={data} owner={true} />
  }
  const view = render(show('verify'))
  expect(screen.getByText(/Preflight pending/)).toBeVisible()
  for (const [operation, state, eligible] of [
    ['preflight', 'D3 blocked', false],
    ['preflight', 'Eligible for D3', true],
    ['approve-dispatch', 'D3 approved, awaiting send evidence', true],
    ['sent', 'Actual dispatch recorded', true],
  ] as const) {
    view.rerender(show(operation, eligible))
    expect(screen.getByText(new RegExp(state))).toBeVisible()
  }
  expect(screen.getByText(/b@example.test/)).toBeVisible()
  expect(screen.getByText(/D3 #18/)).toBeVisible()
  expect(screen.getByText(/lease.docx · v2/)).toBeVisible()
  expect(screen.queryByText(/lease.docx · v3/)).toBeNull()
  expect(view.container.querySelector('form')).toBeNull()
})
