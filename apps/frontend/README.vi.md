# MatterControl frontend

[English](README.md) | **Tiếng Việt**

Giao diện Next.js của MatterControl hỗ trợ quản lý hồ sơ, công việc, bằng chứng và biểu mẫu. Máy chủ Next.js chuyển tiếp các yêu cầu đã xác thực tới API Go.

Kiến trúc: **Hybrid Atomic Design + Feature-Based**.

> README này là bản tiếng Việt. Mọi tài liệu khác trong repo (`docs/`, rules và skills cho AI agent, comment trong code) viết bằng tiếng Anh.

- **Atomic Design** tổ chức các UI component dùng chung (design system).
- **Feature module** tổ chức các chức năng nghiệp vụ.

---

## Tech stack

| Nhóm      | Thư viện                                                                                             | Lý do                                              |
| --------- | ---------------------------------------------------------------------------------------------------- | -------------------------------------------------- |
| Framework | Next.js 16 (App Router, Cache Components), React 19, TypeScript strict                               | Server Components, Server Actions, streaming       |
| Styling   | Tailwind CSS 4, CSS variables (design tokens), `class-variance-authority`, `clsx` + `tailwind-merge` | Token tập trung, variant có type                   |
| Icons     | `lucide-react`                                                                                       | Nhẹ, tree-shakable                                 |
| Form      | Native `<form>` + Zod 4                                                                              | Một schema dùng cho cả client và server validation |
| Data      | Native `fetch` + typed client (`src/lib/api`)                                                        | Không cần thư viện, chạy được ở server và client   |
| Test      | Vitest, React Testing Library, Playwright                                                            | Unit/component + E2E                               |
| Quality   | ESLint (next + boundaries), Prettier, Husky + lint-staged, GitHub Actions                            |                                                    |
| Docs UI   | Storybook 10 (`@storybook/nextjs-vite`, addon a11y)                                                  | Phát triển và xem component độc lập                |

**Cố ý không dùng:**

- **Thư viện UI đầy đủ** (MUI, Ant Design...). Component tự viết, nằm trong repo.
- **Headless library cho Dialog.** Dùng `<dialog>` native: trình duyệt tự lo focus trap, nút Esc và trả focus.
- **TanStack Query.** Demo dùng Server Components + Server Actions là đủ. Khi nào nên thêm: xem [docs/api-integration.md](docs/api-integration.md) (mục "Client-side fetching").
- **Global state** (Redux/Zustand). Chưa có nhu cầu thật; state của filter nằm trên URL.
- **ESLint 10 / TypeScript 6+.** Plugin của `eslint-config-next` 16.4 chưa hỗ trợ (peer dependency). Template đang giữ ESLint 9 và TypeScript 5.9.

## Yêu cầu

- Node.js `^22.23.4`, `^24.22.1` hoặc `>=26.12.1` (mức tối thiểu theo bản vá bảo mật Node tháng 10/2026). Bản dùng chung cho local và CI nằm trong `.nvmrc` (24.22.1); chạy `nvm use` hoặc `fnm use` để chọn đúng version.
- pnpm (version được khóa trong `packageManager` của `package.json`). Cài đặt qua Corepack:

```bash
corepack enable   # một lần trên máy. Sau đó lệnh `pnpm` dùng đúng version của project
```

## Cài đặt và chạy

```bash
pnpm install
cp .env.example .env.local     # tùy chọn: mặc định đã chạy demo mode
pnpm dev                       # http://localhost:3000
```

### Environment

| Biến                   | Phạm vi | Mặc định       | Ý nghĩa                                                                |
| ---------------------- | ------- | -------------- | ---------------------------------------------------------------------- |
| `API_MODE`             | server  | `demo`         | `demo` = dữ liệu in-memory, `rest` = gọi backend thật                  |
| `API_BASE_URL`         | server  | (không có)     | Bắt buộc khi `API_MODE=rest`                                           |
| `API_TOKEN`            | server  | (không có)     | Cấu hình cũ của template. API sản phẩm dùng token của người đăng nhập. |
| `API_TIMEOUT_MS`       | server  | `10000`        | Timeout cho mỗi request                                                |
| `AUTH_ALLOW_ANONYMOUS` | server  | `false`        | Giữ false. Phiên ẩn danh không có token để gọi API sản phẩm.           |
| `NEXT_PUBLIC_APP_NAME` | public  | `Atomic Admin` | Tên app, được inline vào bundle trình duyệt                            |

- Env được validate bằng Zod trong `src/lib/env.ts`. `src/instrumentation.ts` chạy bước kiểm tra này khi server khởi động: cấu hình sai thì process thoát với exit code 1, kèm thông báo rõ ràng.
- Biến có prefix `NEXT_PUBLIC_` sẽ lộ ra trình duyệt. **Không bao giờ** đặt secret vào đó.

## Scripts

| Lệnh                                      | Việc                                                          |
| ----------------------------------------- | ------------------------------------------------------------- |
| `pnpm dev`                                | Dev server (Turbopack)                                        |
| `pnpm build` / `pnpm start`               | Build production / chạy bản build                             |
| `pnpm typecheck`                          | Sinh route types + `tsc --noEmit`                             |
| `pnpm lint` / `pnpm lint:fix`             | ESLint (bao gồm luật phụ thuộc giữa các layer)                |
| `pnpm format` / `pnpm format:check`       | Prettier (tự sắp xếp class Tailwind)                          |
| `pnpm test` / `pnpm test:watch`           | Vitest                                                        |
| `pnpm test:e2e`                           | Playwright (lần đầu: `pnpm exec playwright install chromium`) |
| `pnpm storybook` / `pnpm build-storybook` | Storybook tại http://localhost:6006                           |
| `pnpm check`                              | typecheck + lint + format:check + test + agents:check         |
| `pnpm agents:sync` / `pnpm agents:check`  | Sinh/kiểm tra cấu hình AI agent (xem `docs/ai/README.md`)     |

Pre-commit hook (Husky + lint-staged) tự chạy ESLint và Prettier trên các file đã stage.

## Cấu trúc thư mục

| Thư mục                                                 | Vai trò                                                                          |
| ------------------------------------------------------- | -------------------------------------------------------------------------------- |
| [src/app](src/app)                                      | Định tuyến, bố cục và Route Handlers                                             |
| [src/features](src/features)                            | Nghiệp vụ theo tính năng, gồm hồ sơ, yêu cầu, bằng chứng, biểu mẫu và Term Sheet |
| [src/components](src/components)                        | Thành phần giao diện dùng chung                                                  |
| [src/lib/mc](src/lib/mc)                                | Gọi API và xử lý lỗi phía máy chủ                                                |
| [src/lib/oidc](src/lib/oidc)                            | Đăng nhập và quản lý phiên phía máy chủ                                          |
| [e2e](e2e) · [CI](../../.github/workflows/frontend.yml) | Kiểm thử trình duyệt và các bước CI                                              |

## Testing

```bash
pnpm test                 # unit + component (jsdom)
pnpm exec playwright install chromium   # một lần
pnpm test:e2e             # E2E: chế độ demo trên máy chủ phát triển
```

| Loại      | Vị trí                      | Test gì                                                              |
| --------- | --------------------------- | -------------------------------------------------------------------- |
| Unit      | `*.test.ts` cạnh file nguồn | Schema, repository, HTTP client, Server Actions (đã mock repository) |
| Component | `*.test.tsx` cạnh component | Hành vi và accessibility: role, label, trạng thái disabled/error     |
| E2E       | `e2e/*.spec.ts`             | Điều hướng, focus hộp thoại, lỗi đọc, CSP và tải trước               |

Quy ước:

- Query theo role và label (`getByRole('button', { name: 'Save' })`), không theo class CSS. Test như vậy cũng kiểm tra luôn accessibility.
- Async Server Component không render được bằng RTL. Hãy test logic của nó (repository, schema) bằng unit test, và test cả trang bằng E2E.
- jsdom chưa hỗ trợ `<dialog>.showModal()`. `src/test/setup.ts` có một stub tối thiểu; hành vi focus thật được kiểm tra bằng Playwright.

## AI coding agents

Claude Code, Codex, Antigravity và OpenCode dùng chung một bộ rules và skills: `AGENTS.md` (cổng vào), `docs/ai/rules/` (quy tắc), `.agents/skills/` (skill). Cách dùng và bảo trì: [docs/ai/README.md](docs/ai/README.md).

## Production

```bash
pnpm build && pnpm start
```

> **Authentication (fail-closed)** Tích hợp ZITADEL cục bộ xác thực phiên trong `src/lib/auth-provider.ts`. Lời gọi REST yêu cầu phiên còn hiệu lực phía máy chủ. Xem [Authentication](docs/api-integration.md#8-authentication).

- Demo mode lưu dữ liệu trong RAM của server: **mất khi restart** và **không chia sẻ giữa các instance**. Production phải dùng `API_MODE=rest`.
- Lỗi của Server Action được log ở server. Hãy gắn một error reporter (Sentry, Datadog...) tại `src/lib/action-result.ts` và `src/app/(app)/error.tsx`.
