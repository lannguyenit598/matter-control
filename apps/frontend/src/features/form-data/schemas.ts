import { z } from 'zod'

import { idSchema } from '@/lib/mc/schemas'

// The matter's typed data record for one registration-form family (Hồ sơ đăng ký doanh nghiệp):
// the single source a render merges from. The field vocabulary is closed per family; values are
// deterministic merge inputs only — nothing here guesses. Partial saves are allowed; completeness
// is the render step's gate, not the save's.

// The render section reads only the workspace registry's display fields; the full registry type
// lives in its own feature (features/form-templates). Structural typing keeps the documents page
// free to pass registry rows straight through.
export interface FormTemplateOption {
  id: string
  formCode: string
  title: string
  filename: string
  governingInstrument: string
  sha256: string
  requiredFields: string[]
  createdAt: string
  latest: boolean
}

export const FORM_CODE = 'CHANGE_LEGAL_REP' as const

/** The family's closed vocabulary with its display labels (vi wording is the product's own). */
export const FORM_FIELD_LABELS = {
  TEN_CONG_TY: { vi: 'Tên doanh nghiệp', en: 'Company name' },
  MA_SO_THUE: { vi: 'Mã số thuế / Mã số DN', en: 'Tax code / Enterprise ID' },
  DIA_CHI_TRU_SO: { vi: 'Địa chỉ trụ sở', en: 'Head-office address' },
  NGUOI_DDN_CU: { vi: 'Người đại diện theo pháp luật (cũ)', en: 'Legal representative (former)' },
  SO_NQ: { vi: 'Số nghị quyết', en: 'Resolution number' },
  NGAY_NQ: { vi: 'Ngày nghị quyết', en: 'Resolution date' },
  NGAY_CO_HIEU: { vi: 'Ngày có hiệu lực', en: 'Effective date' },
  NGUOI_DDN_MOI: { vi: 'Người đại diện theo pháp luật (mới)', en: 'Legal representative (new)' },
  CHUC_DANH_MOI: { vi: 'Chức danh mới', en: 'New job title' },
  CCCD_NGUOI_DDN_MOI: { vi: 'Số CCCD (người mới)', en: 'ID card number (new representative)' },
  NGAY_CAP_CCCD_MOI: { vi: 'Ngày cấp CCCD', en: 'ID card issue date' },
  NOI_CAP_CCCD_MOI: { vi: 'Nơi cấp CCCD', en: 'ID card issue place' },
  DIA_CHI_NGUOI_DDN_MOI: { vi: 'Địa chỉ (người mới)', en: 'Address (new representative)' },
  CHU_SO_HUU_HUONG_LOI: { vi: 'Chủ sở hữu hưởng lợi', en: 'Beneficial owner' },
} as const

export type FormFieldCode = keyof typeof FORM_FIELD_LABELS

/** Canonical display order of the family's fields (as the form card groups them). */
export const FORM_FIELD_CODES = Object.keys(FORM_FIELD_LABELS) as FormFieldCode[]

export function isFormFieldCode(code: string): code is FormFieldCode {
  return code in FORM_FIELD_LABELS
}

export const formDataRecordSchema = z.object({
  id: idSchema,
  formCode: z.string(),
  fields: z.record(z.string(), z.string()).catch({}),
  revision: z.number().int(),
  updatedAt: z.string(),
  etag: z.string(),
})
export type FormDataRecord = z.infer<typeof formDataRecordSchema>

// The create receipt is the house createdBody {id, kind, seq} (F-FE-01): the record's revision
// arrives through the GET re-read after refresh, never from the create answer.
export const formDataCreatedSchema = z.object({
  id: idSchema,
  kind: z.string(),
  seq: z.number().int(),
})

export const formDataPatchedSchema = z.object({
  id: idSchema,
  revision: z.number().int(),
  etag: z.string(),
})

export const formRenderedSchema = z.object({
  documentId: idSchema,
  versionId: idSchema,
  filename: z.string(),
  replayed: z.boolean(),
  superseded: z.boolean(),
})
export type FormRendered = z.infer<typeof formRenderedSchema>

export const saveFormDataInputSchema = z.object({
  matterId: idSchema,
  fields: z.record(z.string(), z.string()),
  /** Strong etag of the record as the caller last read it; null when no record exists yet. */
  etag: z.string().min(1).nullable(),
  idempotencyKey: z.string().min(1).max(100),
})

export const renderFormInputSchema = z.object({
  matterId: idSchema,
  templateId: idSchema,
  idempotencyKey: z.string().min(1).max(100),
})
