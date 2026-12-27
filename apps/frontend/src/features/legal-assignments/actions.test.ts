import { it, vi, expect } from 'vitest'
import { changeAssignment } from './actions'
import { assignmentRepository } from './repository'
import { requireSession } from '@/lib/auth'

vi.mock('next/cache', () => ({ revalidatePath: vi.fn() }))
vi.mock('@/lib/auth', () => ({ requireSession: vi.fn() }))
vi.mock('./repository', () => ({ assignmentRepository: { write: vi.fn() } }))

it('checks authority before validation and rejects invalid or cross-path commands', async () => {
  const res = await changeAssignment({ matterId: '../outside', operation: 'approve' })
  expect(requireSession).toHaveBeenCalledWith('legal-assignments:write')
  expect(res.ok).toBe(false)
  expect(assignmentRepository.write).not.toHaveBeenCalled()
})
it('preserves the supplied receipt and tag on retry', async () => {
  const id = '018e8846-caee-7c9a-90ce-9a07251b66e1'
  const command = {
    matterId: id,
    target: id,
    ifMatch: '"current"',
    idempotencyKey: id,
    operation: 'approve',
    body: {},
  }
  vi.mocked(assignmentRepository.write).mockResolvedValue({ id, replayed: true })
  expect(await changeAssignment(command)).toMatchObject({ ok: true, id, replayed: true })
  expect(assignmentRepository.write).toHaveBeenCalledWith(command)
})
