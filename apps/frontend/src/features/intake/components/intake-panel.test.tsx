import { it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { IntakePanel } from './intake-panel'
vi.mock('../actions', () => ({
  createIntakeAction: vi.fn(),
  declineIntakeAction: vi.fn(),
  convertIntakeAction: vi.fn(),
}))
import { intakeRecordSchema, createIntakeInputSchema } from '../schemas'
it('preserves exact source mail and version references without changing ordinary intake', () => {
  const base = { matterId: 'matter', idempotencyKey: 'key', title: 'Lease' }
  expect(
    createIntakeInputSchema.parse({ ...base, attachments: ['mail', 'original'] }).attachments,
  ).toEqual(['mail', 'original'])
  expect(createIntakeInputSchema.safeParse(base).success).toBe(true)
  expect(createIntakeInputSchema.safeParse({ ...base, attachments: ['../outside'] }).success).toBe(
    false,
  )
})

it('retains ordinary work links and shows only the assignments of the consumed intake', () => {
  const t = '2026-12-25T00:00:00Z'
  const row = {
    id: 'intake',
    title: 'Review',
    requestText: 'Lease',
    requester: 'Client',
    status: 'CONVERTED',
    revision: 2,
    receivedAt: t,
    createdAt: t,
    etag: '"revision"',
  }
  const records = [
    intakeRecordSchema.parse(row),
    intakeRecordSchema.parse({ ...row, id: 'ordinary', itemId: 'item' }),
  ]
  render(
    <IntakePanel
      matterId="m"
      records={records}
      members={[]}
      canTriage={false}
      assignments={[
        { id: 'one', intakeId: 'intake', title: 'Check terms' },
        { id: 'two', intakeId: 'intake', title: 'Check annex' },
        { id: 'three', intakeId: 'unrelated', title: 'Other' },
      ]}
    />,
  )
  expect(screen.getAllByRole('link').map((a) => a.getAttribute('href'))).toEqual([
    '/matters/m/legal-assignments/one',
    '/matters/m/legal-assignments/two',
    '/matters/m/work/item',
  ])
})
