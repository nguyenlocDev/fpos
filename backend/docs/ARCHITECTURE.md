# Cấu trúc Project & Luồng Request

## So sánh nhanh với Express/NestJS

| Express/NestJS | Go (project này) |
|---|---|
| `app.use(middleware)` | `middleware/` |
| `router.get('/path', handler)` | `router/` + `handler/` |
| `Controller` | `handler/` |
| `Service` | `usecase/` |
| `Repository / TypeORM` | `infrastructure/repository/` |
| `Entity / Schema` | `domain/entities/` |
| `Interface / Abstract` | `domain/repository/` (interface) |

---

## Luồng một HTTP Request

```
HTTP Request
    │
    ▼
main.go               ← Khởi động server, load .env, kết nối DB
    │
    ▼
router/router.go      ← Đăng ký tất cả routes, gắn middleware vào group
    │
    ▼
middleware/jwt.go     ← Chạy trước handler (nếu route có .Use(JWTAuth))
    │                    Kiểm tra Bearer token, set userID/role vào context
    ▼
handler/*.go          ← Nhận request, parse JSON, validate input
    │                    Gọi usecase, trả JSON response
    ▼
usecase/*.go          ← Business logic (tính toán, kiểm tra rule)
    │                    Không biết gì về HTTP, không biết gì về DB
    ▼
domain/repository/    ← Interface (contract) — usecase chỉ gọi qua interface này
    │                    Giống Abstract class / Interface trong NestJS
    ▼
infrastructure/repository/*.go  ← Implement interface, viết SQL thật
    │
    ▼
infrastructure/db/postgres/     ← Kết nối database
    │
    ▼
PostgreSQL
```

---

## Chi tiết từng thư mục

### `main.go`
- Entry point duy nhất
- Load `.env` → khởi tạo config → kết nối DB → gọi `router.RegisterRoutes`
- **Không thêm logic gì ở đây**, chỉ wire các thành phần lại

---

### `internal/config/`
- Đọc biến môi trường từ `.env` vào struct `Config`
- **Thêm biến env mới** → thêm field vào `Config` và `Load()` ở đây

---

### `internal/transport/http/router/`
- Đăng ký tất cả routes và gắn middleware
- Tương đương file `app.module.ts` (NestJS) hoặc `routes/index.js` (Express)
- **Thêm route mới** → thêm dòng `v1.GET(...)` ở đây

---

### `internal/transport/http/middleware/`
- Hàm chạy **trước** handler
- Hiện có: `jwt.go` — xác thực token, inject `userID` và `role` vào context
- **Thêm middleware mới** (rate limit, logging, CORS...) → tạo file mới ở đây

---

### `internal/transport/http/handler/`
- Nhận HTTP request, parse body/param, gọi usecase, trả response
- Tương đương `Controller` trong NestJS
- **Không viết SQL, không viết business logic ở đây**
- **Thêm API mới** → thêm method vào handler tương ứng hoặc tạo file handler mới

---

### `internal/transport/http/apierror/`
- Centralized error response
- Dùng `apierror.Respond(c, err)` thay vì `c.JSON(...)` trực tiếp với error
- **Không cần sửa** trừ khi muốn thay đổi format lỗi

---

### `internal/transport/http/jwtutil/`
- Helper generate và parse JWT token
- **Không cần sửa** trừ khi muốn thêm claims hoặc đổi thuật toán

---

### `internal/usecase/`
- Business logic thuần túy — không import `gin`, không biết HTTP là gì
- Tương đương `Service` trong NestJS
- Ví dụ: tính total order, hash password, kiểm tra tồn kho trước khi tạo order
- **Thêm logic nghiệp vụ** → thêm method vào usecase tương ứng

---

### `internal/domain/entities/`
- Định nghĩa struct dữ liệu (model)
- Tương đương `Entity` trong TypeORM hoặc `Schema` trong Mongoose
- **Thêm bảng/model mới** → tạo file mới ở đây, ví dụ `category.go`

---

### `internal/domain/repository/`
- Định nghĩa **interface** (contract) cho repository
- Usecase chỉ gọi qua interface này, không gọi thẳng vào DB
- Tương đương `Abstract Repository` hoặc `IRepository` trong NestJS
- **Thêm method DB mới** → khai báo trong interface ở đây trước, rồi implement ở `infrastructure/repository/`

---

### `internal/infrastructure/repository/`
- Implement interface từ `domain/repository/`, viết SQL thật
- Tương đương `TypeORM Repository` hoặc `Mongoose Model`
- **Viết SQL query** → ở đây

---

### `internal/infrastructure/db/postgres/`
- Khởi tạo connection pool đến PostgreSQL
- **Không cần sửa** trừ khi đổi database

---

### `sql/`
- Chứa schema SQL để tạo bảng
- **Thêm bảng mới** → thêm `CREATE TABLE` vào `schema.sql`

---

### `docs/`
- Tài liệu API
- **Cập nhật** mỗi khi thêm/sửa route

---

## Khi thêm một feature mới (ví dụ: Category)

Làm theo thứ tự này:

```
1. sql/schema.sql                          → thêm CREATE TABLE categories
2. domain/entities/category.go             → định nghĩa struct Category
3. domain/repository/category_repository.go → định nghĩa interface
4. infrastructure/repository/category_repository.go → viết SQL
5. usecase/category_usecase.go             → viết business logic
6. handler/category_handler.go             → viết HTTP handler
7. router/router.go                        → đăng ký route mới
```
