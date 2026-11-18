'use server'

import { cookies } from 'next/headers'

import { requireSession } from '@/lib/auth'
import { MESSAGES, fieldFailure, toMcFailure, type McActionResult } from '@/lib/mc/action-result'
import { pathId } from '@/lib/mc/client'
import { oidcConfig } from '@/lib/oidc/config'

import { isDocxFile, MAX_DOCX_BYTES } from './schemas'

export type FormTemplateUploadOutcome = McActionResult & { id?: string }

/** An upload whose answer was lost may have committed: the SAME request with the SAME key is safe. */
const UNKNOWN_RETRY: Extract<McActionResult, { ok: false }> = {
  ok: false,
  kind: 'outcome-unknown',
  error: MESSAGES['outcome-unknown'],
  retrySameKey: true,
}

/**
 * Registration of one official-form template (.docx). The bytes go to the same-origin BFF upload
 * route — never through this action's own body — so the route's same-origin guard and header rules
 * stay the one place that owns the raw backend wire. The key is minted in the browser per selected
 * file and resent unchanged for every retry of that same selection.
 */
export async function uploadFormTemplateAction(
  workspaceId: string,
  form: FormData,
  idempotencyKey: string,
): Promise<FormTemplateUploadOutcome> {
  try {
    await requireSession()
    const cfg = oidcConfig()
    if (!cfg) return { ok: false, kind: 'forbidden', error: MESSAGES.forbidden }
    const ws = pathId(workspaceId)
    const file = form.get('file')
    if (!(file instanceof File)) return fieldFailure('file', 'The upload is incomplete.')
    if (!isDocxFile(file)) return fieldFailure('file', 'Only .docx files are accepted.')
    if (file.size > MAX_DOCX_BYTES)
      return fieldFailure('file', 'That file is larger than the 2 MiB upload limit.')
    const title = String(form.get('title') ?? '').trim()
    if (!title) return fieldFailure('title', 'Enter a title.')
    const instrument = String(form.get('instrument') ?? '').trim()
    const body = new FormData()
    body.set('file', file, file.name)
    body.set('title', title)
    body.set('instrument', instrument)
    // The BFF route authenticates the forwarded call from the session cookie and its Origin rule.
    const session = (await cookies()).get(cfg.sessionCookie)
    if (!session) return { ok: false, kind: 'unauthenticated', error: MESSAGES.unauthenticated }
    let res: Response
    try {
      res = await fetch(`${cfg.appOrigin}/api/workspaces/${ws}/form-templates`, {
        method: 'POST',
        headers: {
          Cookie: `${cfg.sessionCookie}=${session.value}`,
          Origin: cfg.appOrigin,
          'Idempotency-Key': idempotencyKey,
        },
        // The multipart boundary belongs to the runtime: no explicit Content-Type here.
        body,
      })
    } catch {
      return UNKNOWN_RETRY
    }
    const json = (await res.json().catch(() => null)) as FormTemplateUploadOutcome | null
    if (json && json.ok === true) return { ...json, replayed: json.replayed === true }
    if (json && json.ok === false) return { ...json, error: json.error ?? MESSAGES.error }
    // A 2xx or 5xx whose body is unusable may have committed.
    return UNKNOWN_RETRY
  } catch (error) {
    return toMcFailure(error)
  }
}
