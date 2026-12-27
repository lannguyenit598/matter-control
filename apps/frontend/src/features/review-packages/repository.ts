import 'server-only'
import { z } from 'zod'
import { mcRequest, pathId } from '@/lib/mc/client'
import { reviewSchema, type Submission } from './schemas'
const root = (id: string) => '/review-packages/' + pathId(id)
export async function readPackage(id: string) {
  const { data, etag } = await mcRequest(root(id), { schema: reviewSchema })
  return etag ? { data, etag } : null
}
export async function submitReview(c: Submission) {
  await mcRequest(root(c.id) + '/' + c.operation, {
    method: 'POST',
    idempotencyKey: c.key,
    ifMatch: c.etag,
    body: c.body,
    schema: z.object({ id: z.string() }),
  })
}
