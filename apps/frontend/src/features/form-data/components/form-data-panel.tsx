'use client'

import Link from 'next/link'
import { useRouter } from 'next/navigation'
import { useState, useTransition, type FormEvent } from 'react'

import { Button } from '@/components/atoms/button'
import { Input } from '@/components/atoms/input'
import { Select } from '@/components/atoms/select'
import { Alert } from '@/components/molecules/alert'
import { FormField } from '@/components/molecules/form-field'
import { LocalizedText } from '@/components/molecules/localized-text'
import { useLocale } from '@/hooks/use-locale'
import { callMcAction, type McActionResult } from '@/lib/mc/action-result'
import { newIdempotencyKey } from '@/lib/mc/idempotency'

import { renderFormAction, saveFormDataAction, type FormRenderOutcome } from '../actions'
import {
  FORM_FIELD_CODES,
  FORM_FIELD_LABELS,
  type FormDataRecord,
  type FormFieldCode,
  type FormTemplateOption,
} from '../schemas'

type SaveState =
  | { kind: 'idle' }
  | { kind: 'done'; replayed: boolean }
  | { kind: 'failed'; result: Extract<McActionResult, { ok: false }> }

type RenderState =
  | { kind: 'idle' }
  | {
      kind: 'done'
      documentId: string
      filename: string
      replayed: boolean
      superseded: boolean
    }
  | {
      kind: 'failed'
      result: Extract<McActionResult, { ok: false }>
      missing: FormFieldCode[] | null
    }

/** The card's four tidy groups; the former legal representative stays under the company block. */
const GROUPS: { key: string; en: string; vi: string; codes: FormFieldCode[] }[] = [
  {
    key: 'company',
    en: 'Company',
    vi: 'Doanh nghiệp',
    codes: ['TEN_CONG_TY', 'MA_SO_THUE', 'DIA_CHI_TRU_SO', 'NGUOI_DDN_CU'],
  },
  {
    key: 'resolution',
    en: 'Resolution',
    vi: 'Nghị quyết',
    codes: ['SO_NQ', 'NGAY_NQ', 'NGAY_CO_HIEU'],
  },
  {
    key: 'new-representative',
    en: 'New legal representative',
    vi: 'Người đại diện mới',
    codes: [
      'NGUOI_DDN_MOI',
      'CHUC_DANH_MOI',
      'CCCD_NGUOI_DDN_MOI',
      'NGAY_CAP_CCCD_MOI',
      'NOI_CAP_CCCD_MOI',
      'DIA_CHI_NGUOI_DDN_MOI',
    ],
  },
  {
    key: 'beneficial-owner',
    en: 'Beneficial owner',
    vi: 'Chủ sở hữu hưởng lợi',
    codes: ['CHU_SO_HUU_HUONG_LOI'],
  },
]

const DATE_FIELDS = new Set<FormFieldCode>(['NGAY_NQ', 'NGAY_CO_HIEU', 'NGAY_CAP_CCCD_MOI'])

function initialFields(record: FormDataRecord | null): Record<FormFieldCode, string> {
  const out = {} as Record<FormFieldCode, string>
  for (const code of FORM_FIELD_CODES) out[code] = record?.fields[code] ?? ''
  return out
}

/**
 * The matter's registration-form data (ĐKDN). One save is one intent: the first save creates the
 * record with an idempotency key, later saves revise it by CAS (If-Match on the etag the page
 * read). Filling an official template reads exactly this saved data — unsaved edits never reach a
 * render, so the button waits until the record is saved.
 */
export function FormDataPanel({
  matterId,
  record,
  templates,
  canEdit,
}: {
  matterId: string
  record: FormDataRecord | null
  templates: FormTemplateOption[]
  /** Editing and rendering are writes; viewers read the saved data only (F-FE-02). */
  canEdit: boolean
}) {
  const locale = useLocale()
  const router = useRouter()
  const [values, setValues] = useState(() => initialFields(record))
  const [savedValues, setSavedValues] = useState(() => initialFields(record))
  const dirty = FORM_FIELD_CODES.some((code) => values[code] !== savedValues[code])
  const [saveState, setSaveState] = useState<SaveState>({ kind: 'idle' })
  const [saveKey, setSaveKey] = useState(() => newIdempotencyKey())
  const [templateId, setTemplateId] = useState('')
  const [renderState, setRenderState] = useState<RenderState>({ kind: 'idle' })
  const [renderKey, setRenderKey] = useState(() => newIdempotencyKey())
  const [saving, startSaving] = useTransition()
  const [rendering, startRendering] = useTransition()

  const ordered = [...templates].sort(
    (a, b) =>
      Number(b.latest) - Number(a.latest) ||
      (a.createdAt < b.createdAt ? 1 : a.createdAt > b.createdAt ? -1 : 0),
  )

  function set(code: FormFieldCode, value: string) {
    setValues((v) => ({ ...v, [code]: value }))
    setSaveState({ kind: 'idle' })
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!dirty) return
    const hasRecord = record !== null
    startSaving(async () => {
      const r = await callMcAction(
        () =>
          saveFormDataAction({
            matterId,
            fields: values,
            etag: record?.etag ?? null,
            idempotencyKey: saveKey,
          }),
        // A create is receipted (retry with the same key is safe); a CAS PATCH is never resent.
        { receipted: !hasRecord },
      )
      if (r.ok) {
        setSavedValues({ ...values })
        setSaveState({ kind: 'done', replayed: r.replayed === true })
        setSaveKey(newIdempotencyKey())
        router.refresh()
        return
      }
      setSaveState({ kind: 'failed', result: r })
      if (!r.retrySameKey) setSaveKey(newIdempotencyKey())
    })
  }

  function render() {
    if (!templateId) return
    startRendering(async () => {
      const r: FormRenderOutcome = await callMcAction(
        () => renderFormAction({ matterId, templateId, idempotencyKey: renderKey }),
        { receipted: true },
      )
      if (r.ok) {
        setRenderState({
          kind: 'done',
          documentId: r.documentId ?? '',
          filename: r.filename ?? '',
          replayed: r.replayed === true,
          superseded: r.superseded === true,
        })
        setRenderKey(newIdempotencyKey())
        router.refresh()
        return
      }
      setRenderState({ kind: 'failed', result: r, missing: r.missing ?? null })
      if (!r.retrySameKey) setRenderKey(newIdempotencyKey())
    })
  }

  return (
    <div className="flex flex-col gap-4">
      <form
        onSubmit={submit}
        noValidate
        aria-label={locale === 'vi' ? 'Dữ liệu biểu mẫu đăng ký' : 'Registration form data'}
        className="flex flex-col gap-4"
      >
        {GROUPS.map((group) => (
          <fieldset key={group.key} className="grid gap-3 rounded-md border p-3 sm:grid-cols-2">
            <legend className="px-1 text-xs font-semibold text-muted-foreground">
              {locale === 'vi' ? group.vi : group.en}
            </legend>
            {group.codes.map((code) => (
              <FormField
                key={code}
                label={locale === 'vi' ? FORM_FIELD_LABELS[code].vi : FORM_FIELD_LABELS[code].en}
              >
                {(c) => (
                  <Input
                    type={DATE_FIELDS.has(code) ? 'date' : 'text'}
                    name={code}
                    maxLength={500}
                    autoComplete="off"
                    value={values[code]}
                    onChange={(e) => set(code, e.target.value)}
                    disabled={!canEdit}
                    {...c}
                  />
                )}
              </FormField>
            ))}
          </fieldset>
        ))}
        {canEdit && (
          <div className="flex flex-wrap items-center gap-3">
            <Button type="submit" loading={saving} disabled={!dirty}>
              <LocalizedText en="Save" vi="Lưu" />
            </Button>
            {dirty && (
              <p className="text-xs text-muted-foreground">
                <LocalizedText en="You have unsaved changes." vi="Có thay đổi chưa lưu." />
              </p>
            )}
          </div>
        )}
      </form>
      {saveState.kind === 'done' && (
        <p role="status" className="text-sm">
          {saveState.replayed ? (
            <LocalizedText
              en="Already saved: this request had been recorded before."
              vi="Đã lưu: yêu cầu này đã được ghi nhận trước đó."
            />
          ) : (
            <LocalizedText en="Saved." vi="Đã lưu." />
          )}
        </p>
      )}
      {saveState.kind === 'failed' && (
        <Alert
          variant="destructive"
          title={
            saveState.result.kind === 'outcome-unknown' ? (
              <LocalizedText en="Outcome not confirmed" vi="Chưa xác nhận được kết quả" />
            ) : saveState.result.kind === 'stale' ? (
              <LocalizedText en="Out of date" vi="Dữ liệu đã cũ" />
            ) : (
              <LocalizedText en="Could not save" vi="Không thể lưu" />
            )
          }
        >
          {saveState.result.error}
          {saveState.result.kind === 'stale' && (
            <>
              {' '}
              <button type="button" className="underline" onClick={() => router.refresh()}>
                <LocalizedText en="Reload" vi="Tải lại" />
              </button>
            </>
          )}
        </Alert>
      )}

      <section
        aria-label={locale === 'vi' ? 'Điền biểu mẫu chính thức' : 'Fill an official form'}
        className="flex flex-col gap-3 border-t pt-4"
      >
        <h3 className="text-sm font-semibold">
          <LocalizedText en="Fill an official form" vi="Điền biểu mẫu chính thức" />
        </h3>
        {templates.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            <LocalizedText
              en="No template is registered for CHANGE_LEGAL_REP yet: a Workspace OWNER uploads the official .docx first."
              vi="Chưa có biểu mẫu nào cho CHANGE_LEGAL_REP: Chủ sở hữu không gian làm việc cần đăng ký tệp .docx chính thức trước."
            />
          </p>
        ) : canEdit ? (
          <>
            <FormField label={<LocalizedText en="Template" vi="Biểu mẫu" />}>
              {(c) => (
                <Select
                  value={templateId}
                  onChange={(e) => {
                    setTemplateId(e.target.value)
                    setRenderState({ kind: 'idle' })
                  }}
                  placeholder={<LocalizedText en="Choose a template" vi="Chọn biểu mẫu" />}
                  options={ordered.map((t) => ({
                    value: t.id,
                    label: `${t.title} · ${t.governingInstrument}`,
                  }))}
                  {...c}
                />
              )}
            </FormField>
            <div className="flex flex-wrap items-center gap-3">
              <Button
                type="button"
                loading={rendering}
                disabled={!templateId || dirty}
                onClick={render}
              >
                <LocalizedText en="Fill the form" vi="Điền biểu mẫu" />
              </Button>
              {dirty && (
                <p className="text-xs text-muted-foreground">
                  <LocalizedText
                    en="Save your changes first: the form is filled from the saved record."
                    vi="Lưu thay đổi trước: biểu mẫu được điền từ dữ liệu đã lưu."
                  />
                </p>
              )}
            </div>
          </>
        ) : (
          <p className="text-sm text-muted-foreground">
            <LocalizedText
              en="Filling an official form is a write action for editors; you can read the saved data above."
              vi="Điền biểu mẫu chính thức là hành động ghi dành cho biên tập viên; bạn có thể đọc dữ liệu đã lưu ở trên."
            />
          </p>
        )}
        {renderState.kind === 'done' && (
          <>
            {renderState.superseded && (
              <Alert
                variant="info"
                title={
                  <LocalizedText
                    en="A newer template version exists"
                    vi="Đã có phiên bản biểu mẫu mới hơn"
                  />
                }
              >
                <LocalizedText
                  en="This form was filled with the selected (older) template. Check the workspace registry for the current one."
                  vi="Biểu mẫu đã được điền bằng phiên bản đã chọn (cũ hơn). Hãy kiểm tra bộ đăng ký của không gian làm việc để dùng phiên bản hiện hành."
                />
              </Alert>
            )}
            <p role="status" className="text-sm">
              {renderState.replayed && (
                <LocalizedText
                  en="This render had already been stored. "
                  vi="Lượt điền này đã được lưu trước đó. "
                />
              )}
              <Link
                href={`/matters/${matterId}/documents/${renderState.documentId}`}
                className="underline"
              >
                <LocalizedText en="Open the filled form" vi="Mở biểu mẫu đã điền" />
              </Link>
              {renderState.filename && <> — “{renderState.filename}”</>}
            </p>
          </>
        )}
        {renderState.kind === 'failed' && renderState.missing && renderState.missing.length > 0 && (
          <Alert
            variant="destructive"
            title={<LocalizedText en="Missing fields" vi="Thiếu trường dữ liệu" />}
          >
            <LocalizedText
              en="These fields must have values before the template can be filled:"
              vi="Các trường sau cần có giá trị trước khi điền biểu mẫu:"
            />
            <ul className="mt-1 list-disc pl-5">
              {renderState.missing.map((code) => (
                <li key={code}>
                  {locale === 'vi'
                    ? `${FORM_FIELD_LABELS[code].vi} (${code})`
                    : `${FORM_FIELD_LABELS[code].en} (${code})`}
                </li>
              ))}
            </ul>
          </Alert>
        )}
        {renderState.kind === 'failed' &&
          (!renderState.missing || renderState.missing.length === 0) && (
            <Alert
              variant="destructive"
              title={<LocalizedText en="Could not fill the form" vi="Không thể điền biểu mẫu" />}
            >
              {renderState.result.error}
            </Alert>
          )}
      </section>
    </div>
  )
}
