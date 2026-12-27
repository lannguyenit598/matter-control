import 'server-only'
import { z } from 'zod'
import { mcRequest, pathId } from '@/lib/mc/client'
import { assignmentList, type AssignmentInput } from './schemas'

const root = (matterId: string) => `/matters/${pathId(matterId)}`
export const assignmentRepository = {
  list: async (matterId: string) =>
    (await mcRequest(`${root(matterId)}/legal-assignments`, { schema: assignmentList })).data,
  write: async (input: AssignmentInput) => {
    const target = pathId(input.target)
    const route =
      input.operation === 'split'
        ? `intake/${target}/assignments`
        : `legal-assignments/${target}/${input.operation}`
    const res = await mcRequest(`${root(input.matterId)}/${route}`, {
      method: 'POST',
      body: input.body,
      ifMatch: input.ifMatch,
      idempotencyKey: input.idempotencyKey,
      schema: z.object({ id: z.string(), kind: z.string(), seq: z.number() }),
    })
    return { id: res.data.id, replayed: res.replayed }
  },
}
