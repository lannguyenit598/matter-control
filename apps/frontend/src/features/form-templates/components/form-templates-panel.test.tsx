import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { UiLocaleContext } from '@/hooks/use-locale'
import { UUID_V7 } from '@/lib/mc/idempotency'

import { FormTemplatesPanel } from './form-templates-panel'
import type { FormTemplate } from '../schemas'

vi.mock('next/navigation', () => ({ useRouter: () => ({ refresh }) }))
vi.mock('../actions', () => ({ uploadFormTemplateAction: upload }))
const { upload, refresh } = vi.hoisted(() => ({ upload: vi.fn(), refresh: vi.fn() }))

const latest: FormTemplate = {
  id: 'ftpl-2',
  formCode: 'CHANGE_LEGAL_REP',
  title: 'Phụ lục I: Thông tin thay đổi người đại diện',
  filename: 'phu-luc-i-2025.docx',
  governingInstrument: 'ND 168/2025/NĐ-CP + TT 68/2025/TT-BTC',
  sha256: 'abc123',
  requiredFields: ['TEN_CONG_TY', 'SO_NQ'],
  createdAt: '2026-11-10T09:00:00Z',
  latest: true,
}
const older: FormTemplate = {
  ...latest,
  id: 'ftpl-1',
  title: 'Phụ lục I (2021)',
  filename: 'phu-luc-i-2021.docx',
  governingInstrument: 'TT 30/2020/TT-BTC',
  createdAt: '2026-01-05T09:00:00Z',
  latest: false,
}

afterEach(() => {
  vi.clearAllMocks()
})

describe('FormTemplatesPanel', () => {
  it('lists templates with instrument, latest/superseded badge, created date and a download link to the BFF proxy', () => {
    render(<FormTemplatesPanel workspaceId="ws1" items={[older, latest]} />)
    expect(screen.getByText('Phụ lục I (2021)')).toBeInTheDocument()
    expect(screen.getByText('ND 168/2025/NĐ-CP + TT 68/2025/TT-BTC')).toBeInTheDocument()
    expect(screen.getByText('Current')).toBeInTheDocument()
    expect(screen.getByText('Superseded')).toBeInTheDocument()
    const links = screen.getAllByRole('link', { name: 'Download' })
    expect(links.map((l) => l.getAttribute('href'))).toEqual([
      `/api/workspaces/ws1/form-templates/${older.id}/content`,
      `/api/workspaces/ws1/form-templates/${latest.id}/content`,
    ])
  })

  it('shows the empty state when nothing is registered', () => {
    render(<FormTemplatesPanel workspaceId="ws1" items={[]} />)
    expect(screen.getByText('No form templates yet')).toBeInTheDocument()
  })

  it('rejects a non-.docx file on the client before any request', () => {
    render(<FormTemplatesPanel workspaceId="ws1" items={[latest]} />)
    fireEvent.change(screen.getByLabelText(/Template file/), {
      target: { files: [new File(['pdf'], 'form.pdf', { type: 'application/pdf' })] },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Register template' }))
    expect(screen.getByText('Only .docx files are accepted.')).toBeInTheDocument()
    expect(upload).not.toHaveBeenCalled()
  })

  it('uploads the .docx with title and instrument and a UUIDv7 idempotency key, then refreshes', async () => {
    upload.mockResolvedValue({ ok: true, id: 'ftpl-3', replayed: false })
    render(<FormTemplatesPanel workspaceId="ws1" items={[latest]} />)
    fireEvent.change(screen.getByLabelText(/Template file/), {
      target: {
        files: [
          new File(['docx'], 'phu-luc-i.docx', {
            type: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
          }),
        ],
      },
    })
    fireEvent.change(screen.getByLabelText(/^Title/), { target: { value: 'Phụ lục I (2026)' } })
    fireEvent.change(screen.getByLabelText(/Governing instrument/), {
      target: { value: 'ND 168/2025/NĐ-CP' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Register template' }))
    await act(async () => {})
    expect(upload).toHaveBeenCalledTimes(1)
    const [workspaceId, form, key] = upload.mock.calls[0]
    expect(workspaceId).toBe('ws1')
    expect(form).toBeInstanceOf(FormData)
    expect(form.get('file')).toBeInstanceOf(File)
    expect((form.get('file') as File).name).toBe('phu-luc-i.docx')
    expect(form.get('title')).toBe('Phụ lục I (2026)')
    expect(form.get('instrument')).toBe('ND 168/2025/NĐ-CP')
    expect(key).toMatch(UUID_V7)
    expect(refresh).toHaveBeenCalledTimes(1)
    expect(screen.getByText('Registered.')).toBeInTheDocument()
  })

  it('keeps the same key for a retry after an unknown outcome and says nothing was assumed', async () => {
    upload
      .mockResolvedValueOnce({
        ok: false,
        kind: 'outcome-unknown',
        error: 'We could not confirm whether this was saved.',
        retrySameKey: true,
      })
      .mockResolvedValueOnce({ ok: true, id: 'ftpl-3' })
    render(<FormTemplatesPanel workspaceId="ws1" items={[latest]} />)
    const file = new File(['docx'], 'phu-luc-i.docx')
    fireEvent.change(screen.getByLabelText(/Template file/), { target: { files: [file] } })
    fireEvent.change(screen.getByLabelText(/^Title/), { target: { value: 'Phụ lục I' } })
    fireEvent.click(screen.getByRole('button', { name: 'Register template' }))
    await act(async () => {})
    expect(screen.getByText('Outcome not confirmed')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Register template' }))
    await act(async () => {})
    expect(upload.mock.calls[1][2]).toBe(upload.mock.calls[0][2])
  })

  it('shows the registry refusal wording for a rejected template', async () => {
    upload.mockResolvedValue({
      ok: false,
      kind: 'rejected',
      error: 'The change was refused. Nothing was changed.',
      rejection: { code: 'no-merge-fields', message: '', alternatives: [], gates: [], path: [] },
    })
    render(<FormTemplatesPanel workspaceId="ws1" items={[latest]} />)
    fireEvent.change(screen.getByLabelText(/Template file/), {
      target: { files: [new File(['docx'], 'empty.docx')] },
    })
    fireEvent.change(screen.getByLabelText(/^Title/), { target: { value: 'Phụ lục I' } })
    fireEvent.click(screen.getByRole('button', { name: 'Register template' }))
    await act(async () => {})
    expect(
      screen.getByText(/The template contains no \{\{FIELD\}\} merge fields/),
    ).toBeInTheDocument()
  })

  it('renders Vietnamese labels under the vi locale', () => {
    render(
      <UiLocaleContext.Provider value="vi">
        <FormTemplatesPanel workspaceId="ws1" items={[older, latest]} />
      </UiLocaleContext.Provider>,
    )
    expect(screen.getByText('Phiên bản hiện hành')).toBeInTheDocument()
    expect(screen.getByText('Đã thay thế')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Đăng ký biểu mẫu' })).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: 'Tải xuống' })).toHaveLength(2)
  })
})
