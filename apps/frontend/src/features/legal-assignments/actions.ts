'use server'
import { revalidatePath } from 'next/cache'
import { requireSession } from '@/lib/auth'
import { toMcFailure, type McActionResult } from '@/lib/mc/action-result'
import { assignmentRepository } from './repository'
import { assignmentInput } from './schemas'

export async function changeAssignment(input: unknown): Promise<McActionResult> {
  try {
    await requireSession('legal-assignments:write')
    const parsed = assignmentInput.safeParse(input)
    if (!parsed.success)
      return {
        ok: false,
        kind: 'validation',
        error: 'Check the assignment, source files and required fields.',
        fieldErrors: { body: parsed.error.issues.map((i) => i.message) },
      }
    const result = await assignmentRepository.write(parsed.data)
    const base = `/matters/${parsed.data.matterId}`
    revalidatePath(base + '/work')
    if (parsed.data.operation !== 'split')
      revalidatePath(base + '/legal-assignments/' + parsed.data.target)
    return { ok: true, ...result }
  } catch (error) {
    return toMcFailure(error)
  }
}
