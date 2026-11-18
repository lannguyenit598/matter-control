import { z } from 'zod'

import { idSchema, pageOf } from '@/lib/mc/schemas'

// Workspace registry of official registration-form files (Hồ sơ đăng ký doanh nghiệp). A template
// is one immutable .docx row; a newer file for the same family is a new row and the newest one is
// that family's current template. The system never fabricates government forms: the OWNER uploads
// the file from the governing source.

/** The one form family of the first vertical: hồ sơ thay đổi người đại diện theo pháp luật. */
export const FORM_CODE = 'CHANGE_LEGAL_REP' as const

export const formTemplateSchema = z.object({
  id: idSchema,
  formCode: z.string(),
  title: z.string(),
  filename: z.string(),
  governingInstrument: z.string(),
  sha256: z.string(),
  requiredFields: z.array(z.string()).catch([]),
  createdAt: z.string(),
  latest: z.boolean(),
})
export type FormTemplate = z.infer<typeof formTemplateSchema>

export const formTemplatePageSchema = pageOf(formTemplateSchema)

/** Only .docx is accepted at registration, up to 2 MiB; the BFF route mirrors both limits. */
export const MAX_DOCX_BYTES = 2 * 1024 * 1024

export const DOCX_MIME = 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'

export function isDocxFile(file: File): boolean {
  return file.name.toLowerCase().endsWith('.docx')
}
