# MatterControl

**Control Plane for High-Stakes Legal Work**

**The System of Operational Truth for Complex Legal Matters**

MatterControl giúp nhóm pháp lý theo dõi yêu cầu, công việc, bằng chứng và tiến độ hồ sơ trong giao dịch doanh nghiệp. Mỗi Requirement mô tả điều cần đáp ứng. Action ghi nhận công việc cần làm. Hoàn thành công việc và xác minh bằng chứng là hai trạng thái độc lập.

## Mã nguồn và tài liệu

| Thành phần | Điểm bắt đầu |
| --- | --- |
| API Go và PostgreSQL | [Hướng dẫn backend](apps/backend/README.vi.md) · [API](apps/backend/docs/api.md) |
| Giao diện Next.js và BFF | [Hướng dẫn frontend](apps/frontend/README.vi.md) · [Kết nối API](apps/frontend/docs/api-integration.md) |
| Hợp đồng dùng chung | [Định danh, quyền, API, xử lý lệnh và phục hồi](docs/implementation/p0-zcode-execution/local-contract.md) |
| Kiểm thử tích hợp INT-A | [Harness](tools/inta-harness/package.json) |
| Vận hành | [Môi trường thử nghiệm](docs/deployment/walkthrough-env.md) · [Sao lưu và khôi phục](docs/deployment/local-backup-restore.md) |

## Kiểm tra tại máy

Dùng phiên bản Go theo [go.mod](apps/backend/go.mod), Node.js theo [.nvmrc](apps/frontend/.nvmrc) và pnpm theo [package.json](apps/frontend/package.json).

- Trong `apps/backend`, chạy `make check`. Đặt `MC_TEST_DATABASE_URL` trỏ tới PostgreSQL dành riêng cho kiểm thử để chạy các bộ test database. Khi thiếu biến này, các test đó sẽ bị bỏ qua.
- Trong `apps/frontend`, chạy `pnpm install --frozen-lockfile`, `pnpm check` và `pnpm build`. Kiểm thử trạng thái BFF cần database cục bộ riêng tên `mc_fixture` qua `MC_BFF_TEST_DATABASE_URL`.
- Dùng dữ liệu giả khi kiểm thử. Giữ khóa, token và cấu hình môi trường thật ngoài Git.

## Nhánh và kiểm tra tích hợp

`main` là nhánh chuẩn. Tạo thay đổi từ `main` và gửi pull request vào `main`. Khi đồng bộ `develop`, kiểm tra lịch sử hai nhánh và chỉ cập nhật theo hướng fast-forward nếu không có commit riêng. Nếu hai nhánh phân kỳ, giữ lại các commit và xử lý khác biệt trước khi đồng bộ.

Xem các bước kiểm tra trong [Backend CI](.github/workflows/backend.yml) và [Frontend CI](.github/workflows/frontend.yml). Phát hành cần phê duyệt riêng theo [hướng dẫn triển khai thử nghiệm](docs/deployment/pilot-deploy-runbook.md).

## Phạm vi sản phẩm

- [Bối cảnh](docs/product/canonical-product-context.md) · [Nguồn yêu cầu](docs/product/context-provenance.md) · [Dữ liệu giả Project Atlas](docs/product/project-atlas-dataset.md)
- [PRD](docs/requirements/prd.md) · [SRS](docs/requirements/srs.md) · [Ưu tiên P0/P1/P2](docs/requirements/p0-p1-p2-priorities.md)
- [Quy tắc nghiệp vụ](docs/requirements/business-rules.md) · [Phân quyền](docs/requirements/permission-matrix.md) · [Tiêu chí nghiệm thu](docs/requirements/acceptance-criteria.md)
