import { it, expect, vi } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { Reviewer } from './reviewer'
import { loadReview } from '../actions'
vi.mock('next/navigation', () => ({ useRouter: () => ({ refresh: vi.fn() }) }))
vi.mock('../actions', () => ({ loadReview: vi.fn(), submitReviewAction: vi.fn() }))
import { reviewSchema } from '../schemas'
const value = {
  id: '018e8846-caee-7c9a-90ce-9a07251b66e1',
  files: [],
  brief: {
    purpose: 'Lease',
    side: 'Tenant',
    questions: 'Rent?',
    referenceDate: '2026-06-01',
    exclusions: 'Tax',
    recipient: 'Client',
    tierReason: 'Standard',
    deliverables: 'Memo',
    companyPermission: 'UNKNOWN',
    nda: 'NO',
    neutral: true,
    original: 'contract',
    main: 'contract',
    annexes: [],
    suspiciousLocation: '',
    known: [],
    missing: [],
  },
}
it('rejects extra private data at the package boundary', () => {
  expect(reviewSchema.safeParse(value).success).toBe(true)
  expect(reviewSchema.safeParse({ ...value, history: ['draft'] }).success).toBe(false)
})

it('removes the brief, files and draft on the next denied read', async () => {
  const data = reviewSchema.parse({
    ...value,
    files: [{ id: value.id, filename: 'original.docx' }],
  })
  vi.mocked(loadReview).mockResolvedValueOnce({ data, etag: '"current"' }).mockResolvedValue(null)
  const { container } = render(<Reviewer id={value.id} />)
  await screen.findByText('original.docx')
  const draft = container.querySelector('textarea')
  expect(draft).toBeTruthy()
  fireEvent.change(draft!, { target: { value: 'private draft' } })
  fireEvent.focus(window)
  await waitFor(() => expect(screen.queryByText('original.docx')).not.toBeInTheDocument())
  expect(container.querySelector('textarea')).toBeNull()
  expect(container.textContent).not.toContain('Tenant')
  expect(container.querySelector('a[href*="matters"]')).toBeNull()
})
