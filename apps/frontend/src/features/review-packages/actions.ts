'use server'
import { requireSession } from '@/lib/auth'
import { toMcFailure, type McActionResult } from '@/lib/mc/action-result'
import { readPackage, submitReview } from './repository'
import { submissionSchema } from './schemas'
export async function loadReview(id: string) {
  try {
    await requireSession()
    return await readPackage(id)
  } catch {
    return null
  }
}
export async function submitReviewAction(input: unknown): Promise<McActionResult> {
  try {
    await requireSession('review-packages:write')
    const parsed = submissionSchema.safeParse(input)
    if (!parsed.success)
      return { ok: false, kind: 'validation', error: 'Check required fields.', fieldErrors: {} }
    await submitReview(parsed.data)
    return { ok: true }
  } catch (error) {
    return toMcFailure(error)
  }
}
