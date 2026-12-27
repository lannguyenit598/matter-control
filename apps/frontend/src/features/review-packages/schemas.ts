import { z } from 'zod'
const str = z.string()
const id = str.uuid()
export const reviewSchema = z.strictObject({
  id,
  files: z.array(z.strictObject({ id, filename: str })),
  brief: z.strictObject({
    purpose: str,
    side: str,
    questions: str,
    referenceDate: str,
    exclusions: str,
    recipient: str,
    tierReason: str,
    deliverables: str,
    companyPermission: str,
    nda: str,
    neutral: z.literal(true),
    original: str,
    main: str,
    annexes: z.array(str),
    suspiciousLocation: str,
    known: z.array(z.strictObject({ text: str, source: str, confirmed: z.literal(true) })),
    missing: z.array(z.strictObject({ text: str, impact: str, respondent: str })),
  }),
})
const field = str.trim().min(1).max(4000)
export const submissionSchema = z.object({
  id,
  key: id,
  etag: str.min(1),
  operation: z.enum(['submit', 'exposed']),
  body: z.object({
    reason: field.optional(),
    independent: z.boolean().optional(),
    findings: z
      .array(z.object({ location: field, position: field, reason: field }))
      .max(100)
      .optional(),
  }),
})
export type PackageView = { data: z.infer<typeof reviewSchema>; etag: string }
export type Submission = z.infer<typeof submissionSchema>
