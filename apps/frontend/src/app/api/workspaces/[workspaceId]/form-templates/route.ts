import { NextResponse, type NextRequest } from 'next/server'

import { formTemplateRepository } from '@/features/form-templates/repository'
import { isDocxFile, MAX_DOCX_BYTES } from '@/features/form-templates/schemas'
import { requireSession } from '@/lib/auth'
import { toMcFailure } from '@/lib/mc/action-result'
import { UUID_V7 } from '@/lib/mc/idempotency'
import { oidcConfig } from '@/lib/oidc/config'

const STATUS = {
  validation: 422,
  unauthenticated: 401,
  forbidden: 403,
  'not-found': 404,
  stale: 412,
  unavailable: 503,
  'outcome-unknown': 503,
  'key-conflict': 422,
  rejected: 409,
} as const

const MULTIPART = /^multipart\/form-data;\s*boundary=/i

/**
 * Registration of one official-form template (.docx). The browser sends multipart form data; the
 * file's bytes are forwarded to the API untouched as the raw body (Content-Type is the file's
 * media type, the file name travels in X-Filename, the form family, title and governing
 * instrument in the query) and are never stored here. Same-origin POST only (CSRF). The
 * idempotency key makes a retry of the same file safe; the answer is the JSON shape the Server
 * Actions return, so the form recovers like any receipted creation.
 */
export async function POST(
  request: NextRequest,
  ctx: { params: Promise<{ workspaceId: string }> },
) {
  const cfg = oidcConfig()
  if (!cfg || request.headers.get('origin') !== cfg.appOrigin) {
    return NextResponse.json(
      { ok: false, kind: 'forbidden', error: 'Upload origin refused.' },
      { status: 403 },
    )
  }
  try {
    await requireSession()
    const { workspaceId } = await ctx.params
    const key = request.headers.get('idempotency-key') ?? ''
    const contentType = request.headers.get('content-type') ?? ''
    if (!UUID_V7.test(key) || !MULTIPART.test(contentType)) {
      return NextResponse.json(
        { ok: false, kind: 'validation', error: 'The upload is incomplete.' },
        { status: 422 },
      )
    }
    const form = await request.formData()
    const file = form.get('file')
    if (!(file instanceof File)) {
      return NextResponse.json(
        { ok: false, kind: 'validation', error: 'The upload is incomplete.' },
        { status: 422 },
      )
    }
    if (!isDocxFile(file) || file.size > MAX_DOCX_BYTES) {
      return NextResponse.json(
        { ok: false, kind: 'validation', error: 'Only .docx files up to 2 MiB are accepted.' },
        { status: 422 },
      )
    }
    const title = String(form.get('title') ?? '').trim()
    if (title === '' || title.length > 300) {
      return NextResponse.json(
        { ok: false, kind: 'validation', error: 'Enter a title of at most 300 characters.' },
        { status: 422 },
      )
    }
    const instrument = String(form.get('instrument') ?? '').trim()
    if (instrument.length > 300) {
      return NextResponse.json(
        {
          ok: false,
          kind: 'validation',
          error: 'The governing instrument note is over the 300-character limit.',
        },
        { status: 422 },
      )
    }
    // X-Filename is an HTTP header: a name holding characters outside Latin-1 cannot travel as-is,
    // so it is percent-encoded (the .docx extension survives); a plain name passes untouched.
    const filename = /^[\x20-\x7e]*$/.test(file.name) ? file.name : encodeURIComponent(file.name)
    const res = await formTemplateRepository.upload({
      workspaceId,
      file,
      filename,
      title,
      instrument,
      idempotencyKey: key,
    })
    return NextResponse.json(
      { ok: true, id: res.data.id, replayed: res.replayed },
      { status: 201, headers: { 'Cache-Control': 'no-store' } },
    )
  } catch (error) {
    const f = toMcFailure(error)
    // Template registration is a receipted creation: an unconfirmed outcome recovers by resending
    // the SAME key, so the flag must survive the BFF hop even though toMcFailure cannot know it.
    const safe =
      f.kind === 'outcome-unknown' ? { ...f, retrySameKey: true, requiresReread: undefined } : f
    const status = f.kind === 'error' ? 500 : (STATUS[f.kind as keyof typeof STATUS] ?? 500)
    return NextResponse.json(safe, { status, headers: { 'Cache-Control': 'no-store' } })
  }
}
