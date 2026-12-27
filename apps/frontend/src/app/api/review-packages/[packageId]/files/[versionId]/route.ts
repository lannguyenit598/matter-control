import { requireSession } from '@/lib/auth'
import { mcDownload, pathId } from '@/lib/mc/client'

export async function GET(
  _request: Request,
  ctx: { params: Promise<{ packageId: string; versionId: string }> },
) {
  const headers = new Headers({
    'Content-Type': 'application/octet-stream',
    'X-Content-Type-Options': 'nosniff',
    'Cache-Control': 'private, no-store',
  })
  try {
    await requireSession()
    const { packageId, versionId } = await ctx.params
    const response = await mcDownload(
      '/review-packages/' + pathId(packageId) + '/files/' + pathId(versionId),
      330000,
    )
    headers.set('Content-Disposition', response.headers.get('content-disposition') ?? 'attachment')
    return new Response(response.body, { headers })
  } catch {
    return new Response(null, { status: 404, headers })
  }
}
