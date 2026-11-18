import 'server-only'

import { mcRequest, pathId } from '@/lib/mc/client'

import { DOCX_MIME, FORM_CODE, formTemplatePageSchema, formTemplateSchema } from './schemas'

/**
 * Workspace form-template reads and the raw .docx registration command (workspace OWNER only).
 * Every call carries the user's own token; the file's bytes stream to the API untouched.
 */
export const formTemplateRepository = {
  list: async (workspaceId: string) =>
    (
      await mcRequest(`/workspaces/${pathId(workspaceId)}/form-templates`, {
        query: { formCode: FORM_CODE },
        schema: formTemplatePageSchema,
      })
    ).data,

  /**
   * Registers one official-form file: raw .docx bytes as the body, the file name in X-Filename
   * and the form family, title and governing instrument in the query. A retry of the same upload
   * carries the same idempotency key, so the API replays or stores it once.
   */
  upload: (input: {
    workspaceId: string
    file: File
    /** Already Latin-1-safe (the BFF route owns that encoding). */
    filename: string
    title: string
    instrument: string
    idempotencyKey: string
  }) =>
    mcRequest(`/workspaces/${pathId(input.workspaceId)}/form-templates`, {
      method: 'POST',
      query: {
        formCode: FORM_CODE,
        title: input.title,
        instrument: input.instrument || undefined,
      },
      raw: {
        body: input.file.stream(),
        contentType: input.file.type || DOCX_MIME,
        headers: { 'X-Filename': input.filename },
      },
      idempotencyKey: input.idempotencyKey,
      schema: formTemplateSchema,
      timeoutMs: 330_000,
    }),
}
