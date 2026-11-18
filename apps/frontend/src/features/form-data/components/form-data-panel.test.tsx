import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { UiLocaleContext } from '@/hooks/use-locale'
import { UUID_V7 } from '@/lib/mc/idempotency'

import { FormDataPanel } from './form-data-panel'
import type { FormDataRecord, FormTemplateOption } from '../schemas'

vi.mock('next/navigation', () => ({ useRouter: () => ({ refresh }) }))
vi.mock('../actions', () => ({ saveFormDataAction: save, renderFormAction: renderForm }))
const { save, renderForm, refresh } = vi.hoisted(() => ({
  save: vi.fn(),
  renderForm: vi.fn(),
  refresh: vi.fn(),
}))

const record: FormDataRecord = {
  id: 'fdr-1',
  formCode: 'CHANGE_LEGAL_REP',
  fields: { TEN_CONG_TY: 'Công ty TNHH Một', MA_SO_THUE: '0312345678' },
  revision: 3,
  updatedAt: '2026-11-10T09:00:00Z',
  etag: 'W/"fdr-1:3"',
}

const template: FormTemplateOption = {
  id: 'ftpl-2',
  formCode: 'CHANGE_LEGAL_REP',
  title: 'Phụ lục I: Thông tin thay đổi người đại diện',
  filename: 'phu-luc-i-2025.docx',
  governingInstrument: 'ND 168/2025/NĐ-CP + TT 68/2025/TT-BTC',
  sha256: 'abc123',
  requiredFields: ['TEN_CONG_TY'],
  createdAt: '2026-11-10T09:00:00Z',
  latest: true,
}

afterEach(() => {
  vi.clearAllMocks()
})

describe('FormDataPanel', () => {
  it('saves a new record with create (no etag), then revises it with the read etag', async () => {
    save.mockResolvedValue({ ok: true, id: 'fdr-1', replayed: false })
    const { rerender } = render(
      <FormDataPanel canEdit matterId="m1" record={null} templates={[template]} />,
    )
    expect(screen.getByText('Company name')).toBeInTheDocument()
    expect(screen.queryByText('You have unsaved changes.')).not.toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('Company name'), {
      target: { value: 'Công ty TNHH Hai' },
    })
    expect(screen.getByText('You have unsaved changes.')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await act(async () => {})
    expect(save).toHaveBeenCalledTimes(1)
    const firstCall = save.mock.calls[0]![0] as {
      matterId: string
      etag: string | null
      fields: Record<string, string>
      idempotencyKey: string
    }
    expect(firstCall.matterId).toBe('m1')
    expect(firstCall.etag).toBeNull()
    expect(firstCall.fields.TEN_CONG_TY).toBe('Công ty TNHH Hai')
    expect(firstCall.idempotencyKey).toMatch(UUID_V7)
    expect(refresh).toHaveBeenCalledTimes(1)
    expect(screen.queryByText('You have unsaved changes.')).not.toBeInTheDocument()
    expect(screen.getByText('Saved.')).toBeInTheDocument()

    // The page re-reads the record; the next save revises it by CAS with the etag it read.
    save.mockResolvedValue({ ok: true, id: 'fdr-1', revision: 4, etag: 'W/"fdr-1:4"' })
    rerender(
      <FormDataPanel
        key={record.etag}
        canEdit
        matterId="m1"
        record={record}
        templates={[template]}
      />,
    )
    fireEvent.change(screen.getByLabelText(/Tax code/), { target: { value: '0987654321' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await act(async () => {})
    expect(save).toHaveBeenCalledTimes(2)
    const secondCall = save.mock.calls[1]![0] as { etag: string; fields: Record<string, string> }
    expect(secondCall.etag).toBe('W/"fdr-1:3"')
    expect(secondCall.fields.MA_SO_THUE).toBe('0987654321')
    expect(refresh).toHaveBeenCalledTimes(2)
  })

  it('fills the chosen template and links to the rendered document', async () => {
    renderForm.mockResolvedValue({
      ok: true,
      documentId: 'doc-9',
      filename: 'phu-luc-i-2025-filled.docx',
      replayed: false,
      superseded: false,
    })
    render(<FormDataPanel canEdit matterId="m1" record={record} templates={[template]} />)
    fireEvent.change(screen.getByRole('combobox'), { target: { value: template.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Fill the form' }))
    await act(async () => {})
    expect(renderForm).toHaveBeenCalledTimes(1)
    const call = renderForm.mock.calls[0]![0] as {
      matterId: string
      templateId: string
      idempotencyKey: string
    }
    expect(call.matterId).toBe('m1')
    expect(call.templateId).toBe(template.id)
    expect(call.idempotencyKey).toMatch(UUID_V7)
    const link = screen.getByRole('link', { name: 'Open the filled form' })
    expect(link).toHaveAttribute('href', `/matters/m1/documents/doc-9`)
    expect(screen.getByText(/phu-luc-i-2025-filled\.docx/)).toBeInTheDocument()
  })

  it('lists missing field codes with their labels when a render is refused', async () => {
    renderForm.mockResolvedValue({
      ok: false,
      kind: 'rejected',
      error: 'The change was refused. Nothing was changed.',
      missing: ['SO_NQ', 'NGAY_NQ'],
    })
    render(<FormDataPanel canEdit matterId="m1" record={record} templates={[template]} />)
    fireEvent.change(screen.getByRole('combobox'), { target: { value: template.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Fill the form' }))
    await act(async () => {})
    expect(screen.getByText('Missing fields')).toBeInTheDocument()
    expect(screen.getByText('Resolution number (SO_NQ)')).toBeInTheDocument()
    expect(screen.getByText('Resolution date (NGAY_NQ)')).toBeInTheDocument()
  })

  it('warns, without an error, when a newer template version exists for the form code', async () => {
    renderForm.mockResolvedValue({
      ok: true,
      documentId: 'doc-9',
      filename: 'filled.docx',
      replayed: false,
      superseded: true,
    })
    render(<FormDataPanel canEdit matterId="m1" record={record} templates={[template]} />)
    fireEvent.change(screen.getByRole('combobox'), { target: { value: template.id } })
    fireEvent.click(screen.getByRole('button', { name: 'Fill the form' }))
    await act(async () => {})
    expect(screen.getByText('A newer template version exists')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Open the filled form' })).toBeInTheDocument()
    expect(screen.queryByText('Could not fill the form')).not.toBeInTheDocument()
  })

  it('blocks a render while there are unsaved edits, since the form is filled from the saved record', () => {
    renderForm.mockResolvedValue({ ok: true, documentId: 'doc-9' })
    render(<FormDataPanel canEdit matterId="m1" record={record} templates={[template]} />)
    fireEvent.change(screen.getByLabelText('Company name'), {
      target: { value: 'Công ty TNHH Ba' },
    })
    const button = screen.getByRole('button', { name: 'Fill the form' })
    expect(button).toBeDisabled()
    expect(
      screen.getByText('Save your changes first: the form is filled from the saved record.'),
    ).toBeInTheDocument()
    expect(renderForm).not.toHaveBeenCalled()
  })

  it('renders Vietnamese copy under the vi locale', () => {
    render(
      <UiLocaleContext.Provider value="vi">
        <FormDataPanel canEdit matterId="m1" record={record} templates={[template]} />
      </UiLocaleContext.Provider>,
    )
    expect(screen.getByText('Tên doanh nghiệp')).toBeInTheDocument()
    expect(screen.getByText('Người đại diện theo pháp luật (mới)')).toBeInTheDocument()
    // The beneficial owner names both its group and its single field.
    expect(screen.getAllByText('Chủ sở hữu hưởng lợi')).toHaveLength(2)
    expect(screen.getByRole('button', { name: 'Lưu' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Điền biểu mẫu' })).toBeInTheDocument()
  })

  it('hides the write affordances from a viewer who can only read the saved data', () => {
    render(<FormDataPanel canEdit={false} matterId="m1" record={record} templates={[template]} />)
    expect(screen.getByLabelText('Company name')).toBeDisabled()
    expect(screen.queryByRole('button', { name: 'Save' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Fill the form' })).not.toBeInTheDocument()
    expect(
      screen.getByText(
        'Filling an official form is a write action for editors; you can read the saved data above.',
      ),
    ).toBeInTheDocument()
  })
})
