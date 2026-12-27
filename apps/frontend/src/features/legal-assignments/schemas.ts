import { z } from 'zod'

const id = z.string().uuid()
const text = z.string().trim().min(1).max(4000)
const plan = z.object({
  title: text.max(300),
  owner: id,
  dueAt: z.string().datetime({ offset: true }),
})
const permission = z.enum(['UNKNOWN', 'YES', 'NO'])
const brief = z.object({
  purpose: text,
  side: text,
  recipient: text,
  tierReason: text,
  questions: text,
  referenceDate: z.string().date(),
  exclusions: text,
  deliverables: text,
  companyPermission: permission,
  nda: permission,
  suspiciousLocation: z.string().max(1000),
  neutral: z.literal(true),
  known: z
    .array(z.object({ text, source: text, confirmed: z.literal(true) }))
    .min(1)
    .max(100),
  missing: z.array(z.object({ text, impact: text, respondent: text })).max(100),
  original: id,
  main: id,
  annexes: z.array(id).max(100),
})
const issueForm = z.object({
  id: z.union([id, z.literal('')]),
  number: z.string().max(4000),
  class: z.string().max(4000),
  cluster: z.string().max(4000),
  step: z.string().max(4000),
  evidence: z.string().max(4000),
  consequence: z.string().max(4000),
  treatment: z.string().max(4000),
  question: z.string().max(4000),
  dependsOn: z.string().max(4000),
  desired: z.string().max(4000),
  minimum: z.string().max(4000),
  alternative: z.string().max(4000),
  commercialReason: z.string().max(4000),
  substantive: z.boolean(),
  source: z.object({
    role: z.string().max(4000),
    level: z.string().max(4000),
    citation: z.string().max(4000),
    provision: z.string().max(4000),
    access: z.string().max(4000),
    accessDate: z.string().max(4000),
    applicability: z.string().max(4000),
    transition: z.string().max(4000),
    confidence: z.string().max(4000),
  }),
  escalation: z.object({
    number: z.string().max(4000),
    kind: z.string().max(4000),
    text: z.string().max(4000),
    recipient: z.string().max(4000),
    dueDate: z.string().max(4000),
    impact: z.string().max(4000),
  }),
  locations: z
    .array(
      z.object({
        version: z.string().max(4000),
        reference: z.string().max(4000),
        missingOwner: z.string().max(4000),
      }),
    )
    .min(1)
    .max(100),
})
const issue = issueForm.extend({
  revision: z.number(),
  briefRevision: z.number(),
  blocked: z.boolean(),
  confirmedBy: z.string(),
  confirmedAt: z.string(),
  answer: z.string(),
  answeredBy: z.string(),
  answeredAt: z.string(),
})
export type Issue = z.infer<typeof issue>
const comparison = z.object({
  kind: z.enum(['AGREE', 'DISAGREE', 'AUTHOR_ONLY', 'REVIEWER_ONLY']),
  issueId: id,
  rechecked: z.boolean(),
  finding: z.number().int().nonnegative(),
  reason: text,
})
const review = z.object({
  id,
  reviewer: id,
  status: z.string(),
  reason: z.string(),
  current: z.boolean(),
  findings: z.array(z.object({ location: text, position: text, reason: text })),
  comparisons: z.array(comparison),
})
const decision = z.object({
  issueId: id,
  issueRevision: z.number(),
  choice: z.string(),
  terms: z.string(),
  reason: text,
  alternatives: z.string(),
  conditions: z.string(),
  locations: z.array(z.string()),
})
export type Decision = z.infer<typeof decision>
const pair = z.object({ before: id, after: id, editor: id })
const lines = z.array(z.string()).nullable()
const checkedFile = pair.extend({
  hash: z.string(),
  differences: lines,
  internal: lines,
  personal: lines,
  unresolved: lines,
  uninspected: lines,
  warnings: lines,
  tracked: z.boolean(),
  unreadable: z.boolean(),
})
const location = z.object({ issueId: id, version: id, reference: text, passed: z.boolean() })
const link = z.object({
  file: id,
  paragraph: text,
  issueId: z.string(),
  formattingReason: z.string(),
})
const report = z.object({
  rendered: z.boolean(),
  locations: z.array(location).nullable(),
  changes: z.array(link).nullable(),
  reason: z.string(),
  escalationOwner: z.string(),
  dueDate: z.string(),
})
const check = z.object({
  files: z.array(checkedFile),
  required: z.array(location),
  passed: z.boolean(),
  failures: z.number(),
  decisionRevision: z.number(),
  report,
})
const envelope = z.object({
  purpose: text,
  recipients: z.array(z.string().email()).min(1),
  files: z.array(id).min(1),
})
const preflight = envelope.extend({
  summary: text,
  names: z.boolean(),
  annexes: z.boolean(),
  visual: z.boolean(),
  personalReviewed: z.boolean(),
  manual: z.boolean(),
})
const sent = envelope.extend({
  channel: text.max(100),
  reason: text,
  sentAt: z.string().datetime(),
})
const dispatch = preflight.extend({
  channel: z.string(),
  approvalRevision: z.number(),
  summary: z.string(),
  eligible: z.boolean(),
  checkRevision: z.number(),
  hashes: z.array(z.string()),
  sentAt: z.string(),
  reason: z.string(),
})
const revision = z.object({
  check: check.nullable(),
  dispatch: dispatch.nullable(),
  review: review.nullable(),
  decisions: z.array(decision).nullable(),
  issue: issue.nullable(),
  revision: z.number().int(),
  operation: z.string(),
  actor: id,
  at: z.string(),
  plan,
  brief: brief.nullable(),
  gate: z.string(),
  delegate: z.string(),
  reason: z.string(),
  briefRevision: z.number(),
  appointmentRevision: z.number(),
})
const assignment = z.object({
  authorityCurrent: z.boolean(),
  review: review.nullable(),
  issues: z.array(issue),
  reviewClassification: z.boolean(),
  id,
  intakeId: id,
  splitId: id,
  revision: z.number(),
  plan,
  d1: z.string(),
  d2: z.string(),
  approved: z.boolean(),
  brief: brief.nullable(),
  history: z.array(revision),
  etag: z.string(),
})
export const assignmentList = z.object({
  enabled: z.boolean(),
  actor: id,
  sources: z.array(z.object({ id, documentId: id, no: z.number(), filename: z.string() })),
  items: z.array(assignment),
})
export type AssignmentList = z.infer<typeof assignmentList>
export type Assignment = z.infer<typeof assignment>
export type Brief = z.infer<typeof brief>
export type Option = { value: string; label: string }
export type IntakeSource = {
  id: string
  title: string
  requestText: string
  requester: string
  receivedAt: string
  attachments: string[] | null
  status: string
  etag: string
}
const command = z.object({
  matterId: id,
  target: id,
  ifMatch: z.string().min(1).max(200),
  idempotencyKey: id,
})
export const assignmentInput = z.discriminatedUnion('operation', [
  command.extend({
    operation: z.literal('inspect'),
    body: z.object({ files: z.array(pair).min(1).max(24) }),
  }),
  command.extend({ operation: z.literal('verify'), body: report }),
  command.extend({ operation: z.literal('preflight'), body: preflight }),
  command.extend({ operation: z.literal('approve-dispatch'), body: envelope }),
  command.extend({ operation: z.literal('sent'), body: sent }),
  command.extend({ operation: z.literal('discrepancy'), body: sent }),
  command.extend({
    operation: z.literal('decide'),
    body: z.object({ rows: z.array(decision).min(1) }),
  }),
  command.extend({
    operation: z.literal('grant'),
    body: z.object({
      reviewer: id,
      neutral: z.literal(true),
      independent: z.literal(true),
      reason: text,
    }),
  }),
  command.extend({ operation: z.literal('revoke'), body: z.object({ reason: text }) }),
  command.extend({
    operation: z.literal('compare'),
    body: z.object({ rows: z.array(comparison).min(1) }),
  }),
  command.extend({
    operation: z.literal('split'),
    body: z.object({ assignments: z.array(plan).min(1).max(30) }),
  }),
  command.extend({ operation: z.literal('issue'), body: issueForm }),
  command.extend({ operation: z.literal('confirm-source'), body: z.object({ id }) }),
  command.extend({ operation: z.literal('answer'), body: z.object({ id, answer: text }) }),
  command.extend({ operation: z.literal('plan'), body: plan }),
  command.extend({ operation: z.literal('brief'), body: brief }),
  command.extend({
    operation: z.literal('appoint'),
    body: z.object({
      gate: z.enum(['D1', 'D2']),
      delegate: z.union([id, z.literal('')]),
      reason: text.max(1000),
    }),
  }),
  command.extend({ operation: z.literal('approve'), body: z.object({}).strict() }),
])
export type AssignmentInput = z.infer<typeof assignmentInput>
