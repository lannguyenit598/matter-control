import 'server-only'

import { mcRequest, pathId } from '@/lib/mc/client'
import { McError } from '@/lib/mc/errors'

import {
  FORM_CODE,
  formDataCreatedSchema,
  formDataPatchedSchema,
  formDataRecordSchema,
  formRenderedSchema,
  type FormDataRecord,
} from './schemas'

/** The matter's registration-form data reads and commands. Every call carries the user's token. */
export const formRepository = {
  /** The matter's record for the family, or null when none exists yet (the UI shows an empty form). */
  get: async (matterId: string): Promise<FormDataRecord | null> => {
    try {
      const res = await mcRequest(`/matters/${pathId(matterId)}/form-data`, {
        query: { formCode: FORM_CODE },
        schema: formDataRecordSchema,
      })
      // The body's etag is the value the caller must send back verbatim as If-Match; the ETag
      // header is only the fallback when the body omits it.
      return { ...res.data, etag: res.data.etag || (res.etag ?? '') }
    } catch (error) {
      if (error instanceof McError && error.code === 'not-found') return null
      throw error
    }
  },

  /** First save: a receipted creation; one record per (matter, form code), so a race is refused. */
  create: (input: { matterId: string; fields: Record<string, string>; idempotencyKey: string }) =>
    mcRequest(`/matters/${pathId(input.matterId)}/form-data`, {
      method: 'POST',
      body: { formCode: FORM_CODE, fields: input.fields },
      idempotencyKey: input.idempotencyKey,
      schema: formDataCreatedSchema,
    }),

  /** CAS revise keyed by the form code: If-Match carries the etag the caller read. */
  update: (input: { matterId: string; fields: Record<string, string>; etag: string }) =>
    mcRequest(`/matters/${pathId(input.matterId)}/form-data`, {
      method: 'PATCH',
      query: { formCode: FORM_CODE },
      body: { fields: input.fields },
      ifMatch: input.etag,
      schema: formDataPatchedSchema,
    }),

  /** Fills the chosen template from the record and stores the result as a document version. */
  render: (input: { matterId: string; templateId: string; idempotencyKey: string }) =>
    mcRequest(`/matters/${pathId(input.matterId)}/form-renders`, {
      method: 'POST',
      body: { templateId: input.templateId },
      idempotencyKey: input.idempotencyKey,
      schema: formRenderedSchema,
    }),
}
