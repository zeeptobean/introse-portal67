# Đánh Giá Đối Chiếu Backend (`src/backend`) với Tài Liệu `pa/` & `docs-preview/`

> **Mục tiêu:** Tổng hợp các điểm **bị lệch** (deviations) và **còn thiếu** (gaps) của mã nguồn `src/backend/` (kèm `compose.yaml`) khi đối chiếu với bộ tài liệu `pa/` (`T02-PA0.pdf` → `T02-PA4.pdf`) và `docs-preview/`.

---

## Tổng Quan Nhanh

| Tiêu chí | `pa/` (PA2–PA4) & `docs-preview/` | `src/backend/` + `compose.yaml` | Mức độ lệch |
| :--- | :--- | :--- | :--- |
| **Kiến trúc Gateway** | Nginx (`nginx:alpine`, port `80/443`, `portal67-edge`) | Go reverse-proxy (`cmd/gateway`, port `8080`) + Frontend Node SSR (`3000`) | **Lệch hoàn toàn** |
| **Microservices** | 5 HTTP services (`8081`–`8085`) + 1 CLI daemon (`notification-worker`) | 6 HTTP services (`8081`–`8086`) + `gateway` (`8080`) | **Lệch cấu trúc & port** |
| **Authentication** | Stateless JWT (`Access <= 15m`, `Refresh <= 7d`), login `MSSV`/`MSCB`, OAuth/SSO, Demo Switcher | Stateful Session Cookie (`scs/v2` + `pgxstore`), login `email`, Ed25519 internal token (`1m`) | **Lệch hoàn toàn** |
| **Database** | PostgreSQL 16, **46 bảng** chuẩn BCNF trong 4 schema (`auth`, `academic`, `registration`, `affairs`), PK `UUID` | PostgreSQL 18 (dùng `uuidv7()`), ~19 bảng gốc ở `public` + bảng projection/outbox/inbox ở **7 schema**, PK `BIGINT` | **Lệch schema & phiên bản** |
| **Registration Engine** | Redis Lua (`seat_reserve.lua`) → `202 Accepted` + polling `operations/{id}` + write-behind | Đồng bộ trong PostgreSQL transaction (`lockUser` → `lockSection` → `insertEnrollment`) | **Lệch hoàn toàn** |
| **Trùng lịch học** | Cảnh báo không chặn (`CONFLICT_DETECTED`, `BR-03` / `ADR-004`) | Chặn cứng (`ScheduleConflictError`) | **Lệch nghiệp vụ** |
| **`docs-preview/` vs `pa/`** | Thống nhất cùng một chuẩn thiết kế (PA3/PA4) | Prototype tách nhánh (`prototype-v2`) | **Tài liệu khớp nhau** |

---

## Phần 1: Các Điểm Bị Lệch (Deviations / Mismatches)

### 1.1. Hạ tầng, Gateway & Microservices

| Hạng mục | Đặc tả trong `pa/` & `docs-preview/` | Thực tế trong `src/backend/` & `compose.yaml` | Ghi chú / Tham chiếu |
| :--- | :--- | :--- | :--- |
| **API Gateway** | **Nginx (**`nginx:alpine`**)** chạy trên `80/443`, `portal67-edge`, phục vụ static Svelte bundle, TLS termination, rate limit, `X-Request-ID`.                                                         | **Go Gateway** (`cmd/gateway/main.go`, `internal/gateway/gateway.go`) chạy trên `8080`; `frontend` chạy container Node SSR riêng trên `3000`. Có CORS allowlist (`CORS_ALLOWED_ORIGINS`), không có TLS `443`, không có rate limit tại gateway (rate limit login nằm trong `identity-service`). | Thiếu Nginx, TLS và rate limit ở tầng edge. |
| **Danh sách Services & Ports** | • `auth-service` (`8081`)<br>• `academic-service` (`8082`)<br>• `registration-service` (`8083`)<br>• `grades-service` (`8084`)<br>• `affairs-service` (`8085`)<br>• `notification-worker` (CLI daemon) | • `identity-service` (`8081`)<br>• `academic-service` (`8082`)<br>• `affairs-service` (`8083`)<br>• `notification-service` (`8084` — HTTP API)<br>• `registration-service` (`8085`)<br>• `grades-service` (`8086`) | `auth-service` đổi tên thành `identity-service`; port `affairs`/`registration`/`grades` bị đảo; `notification-worker` thành HTTP service. |
| **Phiên bản PostgreSQL** | PostgreSQL **16** Alpine | PostgreSQL **18** Alpine (`postgres:18-alpine`) — bắt buộc vì `00002_domain_events.sql` gọi hàm `uuidv7()` của PG18 | `compose.yaml`, `db/services/00002_domain_events.sql` |

### 1.2. Authentication, Session & RBAC

| Hạng mục | Đặc tả trong `pa/` & `docs-preview/` | Thực tế trong `src/backend/` | Ghi chú / Tham chiếu |
| :--- | :--- | :--- | :--- |
| **Cơ chế xác thực** | **Stateless JWT** (`RS256`/`HS256`, Access `<= 15m`, Refresh `<= 7d`, claims `sub`, `role`, `program_track`, `cohort`). | **Stateful Session Cookie** (`alexedwards/scs/v2` + `pgxstore`) + Redis cache tại gateway + Ed25519 `X-Portal-Identity` nội bộ (TTL `1m`). | `ADR-003`, `NFR-06`, `TC-43` vs `internal/gateway/gateway.go`, `internal/app/sessions.go`. |
| **Định danh đăng nhập** | Đăng nhập bằng **`MSSV` / `MSCB`** (`auth.accounts.identifier`). | Đăng nhập bằng **`email`** (dù bảng `users` có cột `institutional_id`). | `internal/auth/service.go` |
| **Tham số Argon2id** | `64 MB`, `3 iterations`, `2 threads` (`NFR-05`, `ADR-003`). | `19 MiB`, `2 iterations`, `1 thread` (`hashParams`). | `internal/auth/password.go` |
| **RBAC Roles** | 5 DB roles: `STUDENT`, `LECTURER`, `ACADEMIC_STAFF`, `AFFAIRS_STAFF`, `SYSTEM_ADMIN`; phân vai môn học: `PRIMARY`, `CO_LECTURER`, `TA`. | 3 DB roles: `student`, `lecturer`, `staff`; mỗi `section` chỉ có 1 `lecturer_id`. | `db/migrations/00001_auth.sql`, `00002_academics.sql` |

### 1.3. Database, Engine Đăng Ký & Hợp Đồng API

| Hạng mục | Đặc tả trong `pa/` & `docs-preview/` | Thực tế trong `src/backend/` | Ghi chú / Tham chiếu |
| :--- | :--- | :--- | :--- |
| **Cấu trúc Schema & PK** | **46 bảng** chuẩn BCNF chia 4 schema (`auth`, `academic`, `registration`, `affairs`), PK dạng **`UUID`**. | ~19 bảng gốc ở `public` (`db/migrations/`) + các bảng projection/outbox/inbox ở **7 schema** (`identity`, `academic`, `grades`, `registration`, `affairs`, `notification`, `portal67_events`), PK dạng **`BIGINT IDENTITY`**. | Chưa tách `faculties`, `departments`, `programs`, `students`, `lecturers`, `classrooms`, `section_schedules`. |
| **Event Streams** | 1 stream chung `portal67:events` (`ADR-007`). | Tách nhiều stream theo service dưới prefix `p67:v2` (`<prefix>:ev:<stream>`). | `internal/platform/events/redisbroker/` |
| **Engine giữ chỗ đăng ký** | **Redis Lua** (`seat_reserve.lua` / `seat_release.lua`) `<= 10ms` → trả **`202 Accepted` + `operationId`** → polling `GET /api/registration/operations/{id}` → write-behind qua Redis Streams. | **PostgreSQL transaction đồng bộ** (`lockUser` → `lockSection` → `countActive` → `insertEnrollment` + ghi `outbox`), trả về trực tiếp kết quả. | `ADR-007`, `NFR-02` vs `internal/academics/service.go`. |
| **Xử lý trùng lịch học** | **Không chặn (Non-blocking warning)**: trả mã cảnh báo `CONFLICT_DETECTED` nhưng vẫn cho phép đăng ký (`BR-03`, `ADR-004`). | **Chặn cứng (Hard-block)**: trả `ScheduleConflictError` và từ chối đăng ký. | `internal/academics/service.go` (`Register`) |
| **Độ chính xác điểm số** | `NUMERIC(3,1)` (`0.0`–`10.0`, tối đa **1 chữ số thập phân**, `BR-09`, `TC-19` test reject `8.25`). | `NUMERIC(4,2)` (cho phép 2 chữ số thập phân). | `db/migrations/00002_academics.sql` |
| **Loại đơn & Trạng thái đơn từ** | **14 loại đơn** (`request_types`), 6 trạng thái (`SUBMITTED`, `UNDER_REVIEW`, `REQUIRES_INFORMATION`, `APPROVED`, `REJECTED`, `COMPLETED`), có `PUT /api/affairs/requests/{id}` bổ sung thông tin. | **3 loại đơn** (`enrollment_confirmation`, `transcript`, `other`), 3 trạng thái (`pending`, `approved`, `rejected`). | `internal/documents/service.go` |
| **Đường dẫn API, Status Code & Error Format** | • Prefix theo service (`/api/auth/*`, `/api/academic/*`, `/api/registration/*`, `/api/grades/*`, `/api/affairs/*`)<br>• Đăng ký: `POST /api/registration/sections/register` (`202`), drop `DELETE /api/registration/sections/{id}` (`202`/`200`), lỗi ngoài đợt `403`<br>• Health: `/health`<br>• Error: `{"code":"...","message":"..."}` | • Vẫn có prefix theo service (`/api/academic/terms`, `/api/registration/enrollments`, `/api/grades/me/results`, `/api/affairs/document-requests`, `/api/notifications/mine`) nhưng khác tên resource/path cụ thể<br>• Đăng ký: `POST /api/registration/enrollments` (`201`), drop `DELETE /api/registration/enrollments/{id}` (`200`), lỗi ngoài đợt `409`<br>• Health: `/api/health`, `/api/ready`<br>• Error: `{"error":"<text>"}` (không có mã lỗi máy đọc; riêng trùng lịch trả thêm `"conflicts"`) | `internal/routing/routes.go`, `internal/academics/handler.go`, `openapi/openapi.yaml` |

---

## Phần 2: Các Phần Còn Thiếu (Missing) Trong `src/backend/`

### 2.1. Auth, Profile & Dashboard
- [ ] **OAuth 2.0 / OIDC SSO callback** (`GET /api/auth/oauth/callback`, bảng `oauth_identities`, `FR-01`).
- [ ] **Demo Persona Switcher** (`POST /api/auth/demo-login`, `FR-02`).
- [ ] **Student Profile & Dashboard Aggregation** (`FR-04`, `FR-05`): thiếu bảng/trường `program`, `cohort_year`, `academic_status`, `advisor_id`, `contact_phone/address`. Lưu ý `auth.Store.updateUser` đã có trong `internal/auth/store.go` nhưng chưa được nối route.

### 2.2. Academic Catalog & Tổ Chức Đào Tạo
- [ ] **Phân tách hệ Chuẩn vs Đề án (`ADR-008`, `BR-06`):** Chưa có `faculties`, `departments`, `program_types` (`STANDARD` 2 HK/năm vs `PROJECT_BASED` 3 HK/năm), `programs`, `course_prerequisites`.
- [ ] **Đóng gói Lý thuyết – Thực hành (`BR-07`, `ADR-008`):** Chưa có `has_lab` trên `courses`, chưa tách `THEORY` vs `PRACTICE` trên lịch học, chưa có bảng `classrooms` với cơ sở `CS1_NV_CU` / `CS2_LINH_TRUNG`.
- [ ] **API quản trị danh mục cho Staff (`FR-26`):** Thiếu CRUD cho `programs`, `terms`, `courses`, `sections`, `classrooms`, `exam_schedules`, phân công giảng viên (`section_lecturers`) và giám thị (`exam_proctors`).

### 2.3. Registration & Planning
- [ ] **Quản lý Đợt đăng ký (`FR-25`, `BR-01`):** Chưa có `registration_windows` theo từng track/cohort và `drop_deadline` tách riêng khỏi `terms`.
- [ ] **Schedule Planner nháp (`FR-10`, `BR-05`):** Chưa có `planner_drafts`, `planner_items` và `POST /api/registration/planner/save`.
- [ ] **Cross-enrollment Petition (`FR-12`, `BR-06`):** Chưa có `is_cross_enrollment_allowed` và luồng xin học chéo hệ.
- [ ] **Specialization Preferences (`FR-11` / `UC-24`):** Chưa triển khai (tài liệu `docs-preview/` cũng ghi nhận phần này đang deferred ở UI).

### 2.4. Grades, Rubrics & Appeals
- [ ] **Rubric điểm thành phần động (`FR-17`, `BR-10`):** Bảng `grades` hiện chỉ có 1 cột `score`; thiếu `grade_sheets`, `grade_components` (tổng trọng số `= 100%`) và `student_grades` theo từng cột điểm.
- [ ] **Quy trình Four-Eyes (`FR-18`, `FR-19`, `BR-12`, `BR-14`):** Thiếu trạng thái `DRAFT → SUBMITTED → FINALIZED`, luồng trả về `DRAFT` (`/submit`, `/finalize`, `/return`), và ràng buộc chỉ `PRIMARY` lecturer mới được submit.
- [ ] **Quy trình sửa điểm sau chốt (`FR-20`, `BR-13`):** Hiện `grade_revisions` chỉ ghi log khi giảng viên cập nhật trực tiếp; thiếu khóa điểm sau `FINALIZED` và luồng đề xuất/duyệt (`grade_correction_logs` với `requested_by != approved_by`).
- [ ] **Phúc khảo điểm (`FR-24`, `BR-17`):** Chưa có `appeal_windows` và `grade_appeals`.
- [ ] **Tính GPA tích lũy khi học lại (`BR-11`):** Hàm `Results` (`internal/academics/service.go`) hiện cộng hết mọi môn có điểm, chưa lọc lấy **điểm cao nhất** cho môn học lại.

### 2.5. Affairs, Notifications & Phi chức năng (NFR)
- [ ] **11/14 loại đơn hành chính** còn thiếu.
- [ ] **File đính kèm & lịch sử bổ sung đơn (`FR-21`, `BR-15`, `BR-16`):** Thiếu `request_attachments`, `request_revisions`, `tracking_code`, optimistic locking `version`, và volume `affairs_uploads`.
- [ ] **Thông báo chung có đối tượng (`FR-29`):** Hoàn toàn chưa có `announcements` (Markdown, target `GLOBAL` / `PROGRAM` / `FACULTY`).
- [ ] **Đánh dấu đã đọc Notification (`FR-28`):** Bảng `notification.notifications` (`db/services/00003_notifications.sql`) chưa có cột `read_at` và API `PATCH .../read`.
- [ ] **Bulkhead CPU isolation (`NFR-15`):** `compose.yaml` chưa cấu hình `deploy.resources.limits` cho `registration-service`.
- [ ] **Kiểm thử tải & Coverage (`NFR-01`–`NFR-04`, `NFR-13`):** Repo **đã có** `tests/k6/` (`load-latency.js`, `registration-race.js`, `fault-isolation.js`) và CI gate `>= 70%` trong `.github/workflows/backend.yml` (áp dụng cho nhóm core: `auth`, `academics`, `documents`, `gateway`, `service`). Tuy nhiên `NFR-02`/`NFR-03` trong PA viết cho Redis seat engine chưa tồn tại, và các package `tuition`, `notification`, `projections`, `platform/*`, `httpx`, `config` hiện chưa có file `*_test.go`.

---

## Phần 3: Các Mâu Thuẫn Nội Bộ Giữa Các Tài Liệu `pa/`

Trước khi chỉnh sửa code theo tài liệu (hoặc ngược lại), cần lưu ý một số điểm mà chính các file `PA2`/`PA3` và `PA4` đang quy định khác nhau:

| Chủ đề | PA2 / PA3 quy định | PA4 quy định | Code hiện tại đang theo |
| :--- | :--- | :--- | :--- |
| **Trùng lịch khi đăng ký** | PA2 (`BR-03`), PA3 (`ADR-004`), PA4 `TC-16`: Cảnh báo không chặn (`CONFLICT_DETECTED`) | PA4 `DT-1 R7`: Trả `409 Conflict` | **PA4 `DT-1`** (`409` + danh sách `conflicts`) |
| **Độ chính xác điểm số** | `BR-09`, `TC-19`: Tối đa **1 chữ số** thập phân | PA4 `§3.1`: **2 chữ số** thập phân | **PA4 `§3.1`** (`NUMERIC(4,2)`) |
| **Đánh số ngày trong tuần** | PA3 (`section_schedules`): `2–8` | PA4 `§3.1`: `1–7` | **PA4 `§3.1`** (`1–7`) |
| **Đăng ký ngoài đợt** | `AC-F03-04`, `TC-12`: `403 Forbidden` | PA4 `DT-1 R3`: `409 Conflict` | **PA4 `DT-1`** (`409`) |
| **Đọc đơn từ của SV khác** | `TC-06`: `403 Forbidden` | PA4 `DT-7 R2`: `404 Not Found` | **PA4 `DT-7`** (`404`) |
| **Status code khi Drop môn** | PA3 / PA4 `TC-09`: `202 Accepted` | Một số chỗ ghi `200 OK` | **`200 OK`** |

---

## Phần 4: Đánh Giá Đối Chiếu với `docs-preview/`

1. **Mức độ đồng bộ giữa `docs-preview/` và `pa/`:**
   - Các tài liệu kiến trúc trong `docs-preview/design/architecture/` (`system-and-microservices.md`, `domain-and-data-model.md`, `api-and-rbac-spec.md`) **khớp gần như 100% với `PA2`, `PA3`, `PA4`**: cùng mô hình 5 Go services + `notification-worker`, Nginx gateway, 46 bảng trong 4 schema, JWT + Argon2id (`64MB, 3 iter, 2 threads`), Redis Lua + Redis Streams, 14 loại đơn, Four-Eyes gradebook, `STANDARD` vs `PROJECT_BASED`.
2. **Điểm khác biệt nhỏ giữa `docs-preview/` và `pa/`:**
   - `docs-preview/` liệt kê đầy đủ `ADR-005` và `ADR-006` (trong `T02-PA3.pdf` mục 3.6 chỉ liệt kê `ADR-001`–`004`, `007`–`008`).
   - `docs-preview/` chốt cụ thể tổng **46 bảng vật lý** và ghi chú rõ `FR-11` (`UC-24`) bị hoãn ở UI.
3. **Hướng xử lý đề xuất:**
   - `docs-preview/` và `pa/` đang ở **cùng một chuẩn thiết kế**, còn `src/backend/` là một bản cài đặt tách nhánh riêng.
   - Tùy theo kế hoạch bảo vệ/nộp bài, nhóm nên chọn rõ 1 trong 2 hướng:
     - **Hướng A (Đồng bộ code theo tài liệu):** Bổ sung các nghiệp vụ thiếu vào `src/backend/`, đổi conflict thành non-blocking, tách rubric/Four-Eyes/14 loại đơn/announcements, và cân nhắc có chuyển sang Nginx + Redis Lua + JWT hay giữ kiến trúc hiện tại.
     - **Hướng B (Đồng bộ tài liệu theo code):** Nếu giữ nguyên kiến trúc `src/backend/` (Go Gateway + Stateful Session + Outbox/Inbox + DB schema hiện tại) để demo, cần cập nhật lại PA3/PA4/`docs-preview/` và bổ sung phần nghiệp vụ còn thiếu ở **Phần 2** để khớp với test case và SRS.



Great work on this PR — the Auth & RBAC alignment with the PA spec is very clean, especially the RS256 JWT flow (refresh token rotation, reuse detection, Redis deny-list on logout, BFF `HttpOnly` cookie retry) and the unit/integration test coverage across Go (`109` tests) and the frontend (`28` tests). Keeping the Go gateway here makes sense as well.

A few items to check before merging:

1. **PR description vs. commit `b62d903`:**
   The PR body still states *"A TA can read the gradebook but gets 403 when saving grades"*, but the final commit `b62d903` (`fix(rbac): let teaching assistants enter scores`) removed `ErrGradingNotAllowed` so TAs can enter scores per `BR-14`. Please update the PR description to match the final behavior.
                                                                 
2. **Note on TA score visibility (follow-up):**
   Allowing TAs to enter scores aligns with `BR-14`, though since the `grade_sheets` workflow (`DRAFT` -> `SUBMITTED` -> `FINALIZED`) is not implemented yet, any score saved by a TA is immediately visible to students via `/api/grades/me/results`. Fine to keep this PR scoped to Auth/RBAC and address the grade sheet workflow in a follow-up PR.

3. **Full-stack verification before merge:**
   Since the Docker Compose stack, Playwright E2E (`migration.spec.ts`), and k6 scripts haven't been run yet against the new RSA key generation in `migrate-v2` (`JWT_SIGNING_KEY` / `JWT_PUBLIC_KEYS`) and token cookies, please do a quick smoke run with `docker compose --profile prototype-v2 up --build` + `migration.spec.ts` to confirm the end-to-end login/refresh/logout flow works cleanly.                                                                                                               

*(Out of scope for this PR, tracking for follow-up: OAuth/OIDC callback (`FR-01`), Demo Persona Switcher (`FR-02`), and the remaining domain gaps in registration, grades workflow, 14 document request types, and announcements.)*