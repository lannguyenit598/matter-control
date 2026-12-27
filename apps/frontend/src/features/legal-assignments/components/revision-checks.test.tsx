import { it, expect } from 'vitest'
import { changedParagraphs } from './revision-checks'
it('keeps the same paragraph number on two files distinct', () => {
  expect(
    changedParagraphs([
      { after: 'contract', differences: ['#1'] },
      { after: 'annex', differences: ['#1'] },
    ]),
  ).toEqual([
    { file: 'contract', paragraph: '#1' },
    { file: 'annex', paragraph: '#1' },
  ])
})

import { resumeStep } from './next-step'
import type { Assignment } from '../schemas'
it('shows the editor and failed annex row without changing recorded data', () => {
  const item = {
    plan: { owner: 'other' },
    approved: true,
    brief: {},
    review: { status: 'compare' },
    issues: [{ blocked: false }],
    history: [
      {
        operation: 'verify',
        check: {
          passed: false,
          report: {
            reason: 'rent date',
            locations: [{ version: 'annex', passed: false, reference: 'row 4' }],
          },
          files: [{ before: 'annex', editor: 'editor' }],
        },
      },
    ],
  } as unknown as Assignment
  const before = JSON.stringify(item)
  expect(resumeStep({ ...item, authorityCurrent: true }, false)).toMatchObject({
    number: 5,
    actor: 'editor',
    detail: 'row 4 · rent date',
  })
  expect(JSON.stringify(item)).toBe(before)
})
