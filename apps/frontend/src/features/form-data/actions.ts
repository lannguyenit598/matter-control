'use server'

import { revalidatePath } from 'next/cache'
import type { ZodError } from 'zod'

import { requireSession } from '@/lib/auth'
import { toMcFailure, type McActionResult } from '@/lib/mc/action-result'
import { McError } from '@/lib/mc/errors'

import { formRepository } from './repository'
import {
  FORM_FIELD_CODES,
  renderFormInputSchema,
  saveFormDataInputSchema,
  type FormFieldCode,
} from './schemas'

/*
 * Registration-form data commands. The first save is a receipted create (one record per matter
 * and form code); every later save is a CAS PATCH keyed by the form code, whose If-Match carries
 * the etag the caller read. Unknown outcomes are never assumed: a create may retry with the same
 * key, a PATCH must re-read first.
 */

function invalid(error: ZodError): McActionResult {
  const fieldErrors: Record<string, string[]> = {}
  for (const issue of error.issues)
    (fieldErrors[String(issue.path[0] ?? 'form')] ??= []).push(issue.message)
  return { ok: false, kind: 'validation', error: 'Please fix the highlighted fields.', fieldErrors }
}

export async function saveFormDataAction(input: unknown): Promise<McActionResult> {
  let matterId = ''
  let fields: Record<string, string> = {}
  let idempotencyKey = ''
  try {
    await requireSession()
    const p = saveFormDataInputSchema.safeParse(input)
    if (!p.success) return invalid(p.error)
    matterId = p.data.matterId
    idempotencyKey = p.data.idempotencyKey
    // Only the family's closed vocabulary is sent: unknown codes are refused here, never forwarded.
    fields = Object.fromEntries(
      Object.entries(p.data.fields).filter(([code]) =>
        FORM_FIELD_CODES.includes(code as FormFieldCode),
      ),
    )
    if (p.data.etag) {
      try {
        const res = await formRepository.update({ matterId, fields, etag: p.data.etag })
        revalidatePath(`/matters/${matterId}/documents`)
        return { ok: true, id: res.data.id, replayed: res.replayed }
      } catch (error) {
        // The record is gone (or never existed where the etag came from): create instead.
        if (!(error instanceof McError && error.code === 'not-found')) throw error
      }
    }
    try {
      const created = await formRepository.create({ matterId, fields, idempotencyKey })
      revalidatePath(`/matters/${matterId}/documents`)
      return { ok: true, id: created.data.id, replayed: created.replayed }
    } catch (error) {
      // A concurrent first save won the create: revise that record instead — never a second create.
      if (!(
        error instanceof McError &&
        error.code === 'rejected' &&
        error.rejection?.code === 'already-exists'
      ))
        throw error
      const record = await formRepository.get(matterId)
      if (!record) throw error
      const res = await formRepository.update({ matterId, fields, etag: record.etag })
      revalidatePath(`/matters/${matterId}/documents`)
      return { ok: true, id: res.data.id, replayed: res.replayed }
    }
  } catch (error) {
    return toMcFailure(error)
  }
}

export type FormRenderOutcome = McActionResult & {
  documentId?: string
  filename?: string
  replayed?: boolean
  /** True when a newer template version exists for this form code: a warning, never an error. */
  superseded?: boolean
  /** For `missing-fields`: the missing codes, so the panel can show their labels. */
  missing?: FormFieldCode[]
}

export async function renderFormAction(input: unknown): Promise<FormRenderOutcome> {
  try {
    await requireSession()
    const p = renderFormInputSchema.safeParse(input)
    if (!p.success) return invalid(p.error)
    const res = await formRepository.render(p.data)
    revalidatePath(`/matters/${p.data.matterId}/documents`)
    return {
      ok: true,
      documentId: res.data.documentId,
      filename: res.data.filename,
      replayed: res.replayed,
      superseded: res.data.superseded,
    }
  } catch (error) {
    const failure = toMcFailure(error)
    if (
      failure.kind === 'rejected' &&
      error instanceof McError &&
      error.rejection?.code === 'missing-fields'
    )
      return { ...failure, missing: missingFormCodes(error) }
    return failure
  }
}

/** The missing codes ride the problem's field errors; otherwise they appear in the message text. */
function missingFormCodes(error: McError): FormFieldCode[] {
  const codes = new Set<string>([
    ...error.fieldErrors.map((f) => f.field),
    ...(error.rejection?.message.match(/[A-Z][A-Z0-9_]{2,}/g) ?? []),
  ])
  return FORM_FIELD_CODES.filter((code) => codes.has(code))
}
