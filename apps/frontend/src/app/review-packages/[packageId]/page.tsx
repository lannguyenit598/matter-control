import { Suspense } from 'react'
import { Reviewer } from '@/features/review-packages/components/reviewer'
import { ReadFailure } from '@/components/organisms/read-failure'
import { getSession } from '@/lib/auth'
import { pageMetadata } from '@/lib/page-metadata'
export const generateMetadata = pageMetadata('Independent review', 'Rà độc lập')
type Props = { params: Promise<{ packageId: string }> }
export default function Page({ params }: Props) {
  return (
    <Suspense>
      <Package params={params} />
    </Suspense>
  )
}
async function Package({ params }: Props) {
  const { packageId } = await params
  if (!(await getSession()))
    return (
      <ReadFailure kind="sign-in" retryHref={'/review-packages/' + encodeURIComponent(packageId)} />
    )
  return (
    <main className="mx-auto grid w-full max-w-3xl gap-5 p-6">
      <Reviewer key={packageId} id={packageId} />
    </main>
  )
}
