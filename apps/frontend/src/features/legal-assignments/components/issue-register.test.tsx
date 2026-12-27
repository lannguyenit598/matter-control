import { expect, it } from 'vitest'
import { issuePayload } from './issue-register'

it('preserves linked locations and never imports a personal confirmation', () => {
  const issue = issuePayload(
    {
      reference0: 'Clause 5',
      version0: 'lease',
      reference1: 'Annex 2 row 4',
      missing1: 'editor',
      role: 'PRIMARY',
      level: 'S2',
    },
    2,
  )
  expect(issue.locations).toEqual([
    { version: 'lease', reference: 'Clause 5', missingOwner: '' },
    { version: '', reference: 'Annex 2 row 4', missingOwner: 'editor' },
  ])
  expect(issue.source.level).not.toBe('S2')
})
