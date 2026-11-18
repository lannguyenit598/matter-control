import { LocalizedText } from '@/components/molecules/localized-text'
import Link from 'next/link'
import { Suspense } from 'react'

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/atoms/card'
import { Skeleton } from '@/components/atoms/skeleton'
import { PageHeader } from '@/components/molecules/page-header'
import { ReadFailure } from '@/components/organisms/read-failure'
import { FormDataPanel } from '@/features/form-data/components/form-data-panel'
import { formRepository } from '@/features/form-data/repository'
import { formTemplateRepository } from '@/features/form-templates/repository'
import { mailRepository } from '@/features/mail/repository'
import { MailPanel } from '@/features/mail/components/mail-panel'
import { matterRepository } from '@/features/matters/repository'
import { CreateDocumentForm } from '@/features/proof/components/document-forms'
import { proofRepository } from '@/features/proof/repository'
import { getSession } from '@/lib/auth'
import { attempt } from '@/lib/mc/errors'
import { pageMetadata } from '@/lib/page-metadata'

export const generateMetadata = pageMetadata('Documents', 'Tài liệu')

export default function DocumentsPage({ params }: PageProps<'/matters/[matterId]/documents'>) {
  return (
    <Suspense fallback={<Skeleton className="h-96 w-full" />}>
      <Documents params={params} />
    </Suspense>
  )
}

async function Documents({ params }: Pick<PageProps<'/matters/[matterId]/documents'>, 'params'>) {
  const { matterId } = await params
  const here = `/matters/${matterId}/documents`
  if (!(await getSession())) return <ReadFailure kind="sign-in" retryHref={here} />
  // Mail capture starts in parallel with the main read (they are independent), and stays on its
  // own attempt: a mail endpoint outage must not take the documents page down.
  const mail = attempt(() => mailRepository.list(matterId))
  const read = await attempt(async () => {
    const [matter, docs] = await Promise.all([
      matterRepository.get(matterId),
      proofRepository.documents(matterId),
    ])
    return { matter: matter.matter, docs: docs.items }
  })
  if (!read.ok) return <ReadFailure kind={read.kind} retryHref={here} subject="matter" />
  const { matter, docs } = read.value
  const mailRead = await mail
  // The registration-form card reads on its own attempt (an outage there must not take the
  // documents page down). The templates read powers only its render section and may be absent —
  // a matter member without workspace read still sees and edits the data fields.
  const [formRead, templatesRead] = await Promise.all([
    attempt(() => formRepository.get(matterId)),
    attempt(() => formTemplateRepository.list(matter.workspaceId)),
  ])
  const canEdit = matter.callerRole === 'OWNER' || matter.callerRole === 'EDITOR'
  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={matter.title}
        description={
          <LocalizedText en="Documents and their versions" vi="Tài liệu và các phiên bản" />
        }
        actions={canEdit && <CreateDocumentForm matterId={matterId} matterTitle={matter.title} />}
      />
      <Card>
        <CardHeader>
          <CardTitle>
            <LocalizedText en="Documents" vi="Tài liệu" />
          </CardTitle>
          <CardDescription>
            <LocalizedText
              en="Every upload is an immutable version. Only an owner makes a version current."
              vi="Mỗi lần tải lên tạo một phiên bản bất biến. Chỉ chủ sở hữu được chọn phiên bản hiện hành."
            />
          </CardDescription>
        </CardHeader>
        <CardContent>
          {docs.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              <LocalizedText en="No documents yet." vi="Chưa có tài liệu." />{' '}
              {canEdit && (
                <LocalizedText
                  en="Use New document at the top of the page."
                  vi="Dùng nút Tài liệu mới ở đầu trang."
                />
              )}
            </p>
          ) : (
            <ul className="flex flex-col divide-y">
              {docs.map((d) => (
                <li key={d.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
                  <Link href={`/matters/${matterId}/documents/${d.id}`} className="underline">
                    {d.name}
                  </Link>
                  <span className="text-sm text-muted-foreground">
                    {d.currentVersionId ? 'Has a current version' : 'No current version'}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
      {mailRead.ok && (
        <Card>
          <CardHeader>
            <CardTitle>
              <LocalizedText en="Email capture (.eml)" vi="Ghi nhận email (.eml)" />
            </CardTitle>
            <CardDescription>
              <LocalizedText
                en="Every .eml upload becomes an immutable document version of this matter."
                vi="Mỗi tệp .eml tải lên tạo một phiên bản tài liệu bất biến của hồ sơ này."
              />
            </CardDescription>
          </CardHeader>
          <CardContent>
            <MailPanel matterId={matterId} items={mailRead.value.items} />
          </CardContent>
        </Card>
      )}
      {formRead.ok && (
        <Card>
          <CardHeader>
            <CardTitle>
              <LocalizedText
                en="Registration form data (ĐKDN)"
                vi="Dữ liệu biểu mẫu đăng ký doanh nghiệp (ĐKDN)"
              />
            </CardTitle>
            <CardDescription>
              <LocalizedText
                en="The matter's typed data for the registration form. Filling an official template reads exactly this saved data — nothing is inferred."
                vi="Dữ liệu có cấu trúc của hồ sơ cho biểu mẫu đăng ký. Việc điền biểu mẫu chính thức đọc đúng dữ liệu đã lưu này — không suy đoán gì thêm."
              />
            </CardDescription>
          </CardHeader>
          <CardContent>
            <FormDataPanel
              key={formRead.value?.etag ?? 'empty'}
              matterId={matterId}
              record={formRead.value}
              templates={templatesRead.ok ? templatesRead.value.items : []}
              canEdit={canEdit}
            />
          </CardContent>
        </Card>
      )}
    </div>
  )
}
