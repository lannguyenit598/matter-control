'use client'

import { useRef, useState, useTransition, type FormEvent } from 'react'
import { useRouter } from 'next/navigation'

import { Badge } from '@/components/atoms/badge'
import { Button } from '@/components/atoms/button'
import { Input } from '@/components/atoms/input'
import { Alert } from '@/components/molecules/alert'
import { EmptyState } from '@/components/molecules/empty-state'
import { FormField } from '@/components/molecules/form-field'
import { LocalizedInstant } from '@/components/molecules/localized-instant'
import { LocalizedText } from '@/components/molecules/localized-text'
import { useLocale } from '@/hooks/use-locale'
import { callMcAction, type McActionResult } from '@/lib/mc/action-result'
import { newIdempotencyKey } from '@/lib/mc/idempotency'

import { uploadFormTemplateAction, type FormTemplateUploadOutcome } from '../actions'
import { isDocxFile, MAX_DOCX_BYTES, type FormTemplate } from '../schemas'

type UploadState =
  | { kind: 'idle' }
  | { kind: 'done'; replayed: boolean }
  | { kind: 'failed'; result: Extract<McActionResult, { ok: false }> }

/** The registry's own refusal wording for a rejected .docx; anything else keeps the shared copy. */
function rejectionCopy(code: string | undefined): { en: string; vi: string } | null {
  switch (code) {
    case 'invalid-template':
      return {
        en: 'That file is not a valid .docx form template. Nothing was stored.',
        vi: 'Tệp không phải biểu mẫu .docx hợp lệ. Không lưu gì cả.',
      }
    case 'no-merge-fields':
      return {
        en: 'The template contains no {{FIELD}} merge fields. Add them to the official file, then upload again. Nothing was stored.',
        vi: 'Biểu mẫu không có trường ghép {{FIELD}} nào. Hãy bổ sung vào tệp gốc rồi tải lên lại. Không lưu gì cả.',
      }
    case 'unknown-field':
    case 'unknown-field-codes':
      return {
        en: 'The template references field codes outside the CHANGE_LEGAL_REP vocabulary. Nothing was stored.',
        vi: 'Biểu mẫu dùng mã trường ngoài bộ mã của CHANGE_LEGAL_REP. Không lưu gì cả.',
      }
    case 'too-large':
      return {
        en: 'That file is larger than the 2 MiB registry limit. Nothing was stored.',
        vi: 'Tệp lớn hơn giới hạn 2 MiB của bộ đăng ký. Không lưu gì cả.',
      }
    default:
      return null
  }
}

/**
 * Workspace OWNER registry of official registration-form templates (ĐKDN). Uploading one .docx is
 * a receipted creation: the key is minted per selected file and reused for every retry of that
 * same selection; a different file is a new intent. Superseded rows stay listed for provenance.
 */
export function FormTemplatesPanel({
  workspaceId,
  items,
}: {
  workspaceId: string
  items: FormTemplate[]
}) {
  const locale = useLocale()
  const router = useRouter()
  const formRef = useRef<HTMLFormElement>(null)
  const [file, setFile] = useState<File | null>(null)
  const [title, setTitle] = useState('')
  const [instrument, setInstrument] = useState('')
  const [key, setKey] = useState(() => newIdempotencyKey())
  const [clientError, setClientError] = useState<string | null>(null)
  const [state, setState] = useState<UploadState>({ kind: 'idle' })
  const [pending, start] = useTransition()

  function pick(chosen: File | null) {
    setFile(chosen)
    setClientError(null)
    setState({ kind: 'idle' })
    // A different file is a different intent, so it gets a different key even after a failure.
    setKey(newIdempotencyKey())
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!file) return
    if (!isDocxFile(file)) {
      setClientError(locale === 'vi' ? 'Chỉ nhận tệp .docx.' : 'Only .docx files are accepted.')
      return
    }
    if (file.size > MAX_DOCX_BYTES) {
      setClientError(
        locale === 'vi'
          ? 'Tệp lớn hơn giới hạn 2 MiB.'
          : 'That file is larger than the 2 MiB limit.',
      )
      return
    }
    const form = new FormData()
    form.set('file', file)
    form.set('title', title)
    form.set('instrument', instrument)
    start(async () => {
      const r: FormTemplateUploadOutcome = await callMcAction(
        () => uploadFormTemplateAction(workspaceId, form, key),
        { receipted: true },
      )
      if (r.ok) {
        setState({ kind: 'done', replayed: r.replayed === true })
        setFile(null)
        setTitle('')
        setInstrument('')
        setKey(newIdempotencyKey())
        formRef.current?.reset()
        router.refresh()
        return
      }
      setState({ kind: 'failed', result: r })
      // An unknown outcome keeps the key: retrying the same file resends the same receipted request.
      if (!r.retrySameKey) setKey(newIdempotencyKey())
    })
  }

  return (
    <div className="flex flex-col gap-4">
      <form
        ref={formRef}
        onSubmit={submit}
        noValidate
        aria-label={locale === 'vi' ? 'Đăng ký biểu mẫu' : 'Register a form template'}
        className="flex flex-col gap-3"
      >
        <p className="text-xs text-muted-foreground">
          <LocalizedText
            en="Form family: CHANGE_LEGAL_REP — change of the legal representative (hồ sơ đăng ký doanh nghiệp)."
            vi="Nhóm biểu mẫu: CHANGE_LEGAL_REP — thay đổi người đại diện theo pháp luật (hồ sơ đăng ký doanh nghiệp)."
          />
        </p>
        <FormField
          label={<LocalizedText en="Template file (.docx)" vi="Tệp biểu mẫu (.docx)" />}
          required
          hint={
            <LocalizedText
              en="The official file from the governing source, containing {{FIELD}} merge fields; 2 MiB max."
              vi="Tệp chính thức theo văn bản pháp luật, có sẵn các trường ghép {{FIELD}}; tối đa 2 MiB."
            />
          }
          error={clientError ?? undefined}
        >
          {(c) => (
            <Input
              type="file"
              name="file"
              accept=".docx"
              onChange={(e) => pick(e.target.files?.[0] ?? null)}
              {...c}
            />
          )}
        </FormField>
        <div className="grid gap-3 sm:grid-cols-2">
          <FormField label={<LocalizedText en="Title" vi="Tiêu đề" />} required>
            {(c) => (
              <Input
                name="title"
                maxLength={300}
                autoComplete="off"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                {...c}
              />
            )}
          </FormField>
          <FormField
            label={<LocalizedText en="Governing instrument" vi="Văn bản pháp luật điều chỉnh" />}
            hint={
              <LocalizedText
                en="e.g. ND 168/2025/NĐ-CP + TT 68/2025/TT-BTC"
                vi="Ví dụ: ND 168/2025/NĐ-CP + TT 68/2025/TT-BTC"
              />
            }
          >
            {(c) => (
              <Input
                name="instrument"
                maxLength={300}
                autoComplete="off"
                value={instrument}
                onChange={(e) => setInstrument(e.target.value)}
                {...c}
              />
            )}
          </FormField>
        </div>
        <div>
          <Button type="submit" loading={pending} disabled={!file}>
            <LocalizedText en="Register template" vi="Đăng ký biểu mẫu" />
          </Button>
        </div>
      </form>
      {state.kind === 'done' && (
        <p role="status" className="text-sm">
          {state.replayed ? (
            <LocalizedText
              en="This template had already been registered."
              vi="Biểu mẫu này đã được đăng ký trước đó."
            />
          ) : (
            <LocalizedText en="Registered." vi="Đã đăng ký." />
          )}
        </p>
      )}
      {state.kind === 'failed' && (
        <Alert
          variant="destructive"
          title={
            state.result.kind === 'outcome-unknown' ? (
              <LocalizedText en="Outcome not confirmed" vi="Chưa xác nhận được kết quả" />
            ) : (
              <LocalizedText en="Registration failed" vi="Đăng ký thất bại" />
            )
          }
        >
          {rejectionCopy(state.result.rejection?.code)?.[locale] ?? state.result.error}
        </Alert>
      )}
      {items.length === 0 ? (
        <EmptyState
          titleAs="h3"
          className="py-8"
          title={<LocalizedText en="No form templates yet" vi="Chưa có biểu mẫu nào" />}
          description={
            <LocalizedText
              en="A Workspace OWNER registers the official .docx from the governing source; rendering later fills it with this workspace's matter data."
              vi="Chủ sở hữu không gian làm việc đăng ký tệp .docx chính thức theo văn bản pháp luật; hệ thống sẽ điền dữ liệu hồ sơ vào biểu mẫu này."
            />
          }
        />
      ) : (
        <ul
          className="flex flex-col divide-y rounded-lg border bg-card"
          aria-label={locale === 'vi' ? 'Biểu mẫu đã đăng ký' : 'Registered form templates'}
        >
          {items.map((t) => (
            <TemplateRow key={t.id} workspaceId={workspaceId} template={t} />
          ))}
        </ul>
      )}
    </div>
  )
}

/** One registry row: title, governing instrument, latest/superseded badge, created date, download. */
function TemplateRow({
  workspaceId,
  template: t,
}: {
  workspaceId: string
  template: FormTemplate
}) {
  const locale = useLocale()
  return (
    <li className="flex flex-wrap items-start justify-between gap-2 px-4 py-2">
      <div className="flex min-w-0 flex-col gap-0.5">
        <span className="text-sm font-medium break-words">{t.title}</span>
        {t.governingInstrument && (
          <span className="text-xs break-words text-muted-foreground">{t.governingInstrument}</span>
        )}
        <span className="text-xs break-words text-muted-foreground">{t.filename}</span>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        <Badge variant={t.latest ? 'success' : 'neutral'}>
          {locale === 'vi'
            ? t.latest
              ? 'Phiên bản hiện hành'
              : 'Đã thay thế'
            : t.latest
              ? 'Current'
              : 'Superseded'}
        </Badge>
        <LocalizedInstant iso={t.createdAt} className="text-xs text-muted-foreground" />
        <a
          href={`/api/workspaces/${workspaceId}/form-templates/${t.id}/content`}
          className="text-sm underline underline-offset-2"
        >
          <LocalizedText en="Download" vi="Tải xuống" />
        </a>
      </div>
    </li>
  )
}
