import { describe, expect, it } from 'vitest'

import { formDataCreatedSchema } from './schemas'

// Contract pin against the backend's createdBody (productapi/evidence_handlers.go): a create
// answer is {id, kind, seq} — revision arrives through the GET re-read, never from the create
// answer (F-FE-01). A schema drift here previously turned every first save into
// "Outcome not confirmed" even though the receipt had committed.
describe('formDataCreatedSchema (house createdBody contract)', () => {
  it('parses the exact backend create receipt', () => {
    const parsed = formDataCreatedSchema.safeParse({
      id: '01990b26-8f3e-7c31-a5d2-9b8f5a1c2d3e',
      kind: 'FORM_DATA',
      seq: 12,
    })
    expect(parsed.success).toBe(true)
  })

  it('rejects a payload without the house fields', () => {
    expect(
      formDataCreatedSchema.safeParse({ id: '01990b26-8f3e-7c31-a5d2-9b8f5a1c2d3e' }).success,
    ).toBe(false)
    expect(
      formDataCreatedSchema.safeParse({ id: '01990b26-8f3e-7c31-a5d2-9b8f5a1c2d3e', revision: 1 })
        .success,
    ).toBe(false)
  })
})
