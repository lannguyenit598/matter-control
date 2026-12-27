import { expect, it } from 'vitest'
import { orderIssues } from './decision-panel'
it('puts the prerequisite before dependent edits without changing the source list', () => {
  const data = [
    { id: 'lease', dependsOn: 'annex' },
    { id: 'annex', dependsOn: '' },
  ]
  expect(orderIssues(data).map((v) => v.id)).toEqual(['annex', 'lease'])
  expect(data[0]?.id).toBe('lease')
})
