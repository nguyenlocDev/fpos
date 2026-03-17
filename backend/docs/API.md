# API Routes Documentation

Base URL: `/api/v1`

---

## Auth

### POST `/auth/login`
**Public**

Request:
```json
{ "email": "string", "password": "string" }
```
Response `200`:
```json
{ "id": 1, "email": "string", "role": "string", "token": "jwt_token" }
```
Errors: `400` bad request, `401` unauthorized

---

## Products

### GET `/products`
**Public** — Lấy danh sách tất cả sản phẩm

Response `200`:
```json
[{ "id": 1, "name": "string", "sku": "string", "type": "food|goods|drink", "price": 1000, "is_active": true }]
```

### GET `/products/:id`
**Public** — Lấy sản phẩm theo ID

Response `200`:
```json
{ "id": 1, "name": "string", "sku": "string", "type": "food|goods|drink", "price": 1000, "is_active": true }
```
Errors: `400` invalid id, `404` not found

### POST `/products` 🔒
**JWT Required** — Tạo sản phẩm mới

Request:
```json
{ "name": "string", "sku": "string", "type": "food|goods|drink", "price": 1000, "is_active": true }
```
Response `201`:
```json
{ "id": 1 }
```
Errors: `400` bad request, `500` server error

### PUT `/products/:id` 🔒
**JWT Required** — Cập nhật sản phẩm

Request:
```json
{ "name": "string", "sku": "string", "type": "food|goods|drink", "price": 1000, "is_active": true }
```
Response `200`:
```json
{ "message": "updated" }
```
Errors: `400` invalid id / bad request, `500` server error

---

## Orders

### POST `/orders` 🔒
**JWT Required** — Tạo đơn hàng

Request:
```json
{
  "code": "string",
  "items": [{ "product_id": 1, "quantity": 2, "price": 1000 }]
}
```
Response `201`:
```json
{ "id": 1 }
```
> Total tự tính = sum(price × quantity)

Errors: `400` bad request, `500` server error

### GET `/orders/:id` 🔒
**JWT Required** — Lấy đơn hàng theo ID

Response `200`:
```json
{
  "order": { "id": 1, "code": "string", "status": "pending|paid|cancelled", "total": 2000, "created_by": 1 },
  "items": [{ "id": 1, "order_id": 1, "product_id": 1, "quantity": 2, "price": 1000 }]
}
```
Errors: `400` invalid id, `404` not found

---

## Inventory

### GET `/inventory/:productId` 🔒
**JWT Required** — Lấy tồn kho theo sản phẩm

Response `200`:
```json
{ "id": 1, "product_id": 1, "quantity": 100, "location": "string" }
```
Errors: `400` invalid id, `404` not found

### POST `/inventory/:productId/adjust` 🔒
**JWT Required** — Điều chỉnh số lượng tồn kho

Request:
```json
{ "delta": 10 }
```
> `delta` dương = nhập kho, âm = xuất kho

Response `200`:
```json
{ "message": "adjusted" }
```
Errors: `400` invalid id / bad request, `500` server error

---

## Error Response Format

```json
{ "error": "string", "message": "string" }
```

| Code | Meaning |
|------|---------|
| 400  | Bad Request — sai input |
| 401  | Unauthorized — thiếu/sai token |
| 404  | Not Found |
| 500  | Internal Server Error |

---

## Flow Diagram

```
Client
  │
  ├─ POST /auth/login ──────────────────► AuthHandler → AuthUsecase → AuthRepo → DB
  │                                                                              ↓
  │                                                                         return User + token
  │
  ├─ [Public] GET /products ───────────► ProductHandler → ProductUsecase → ProductRepo → DB
  │
  └─ [🔒 Bearer Token]
       │
       ├─ JWTAuth Middleware (validate token)
       │
       ├─ POST /products ──────────────► ProductHandler → ProductUsecase → ProductRepo → DB
       ├─ PUT  /products/:id ──────────► ProductHandler → ProductUsecase → ProductRepo → DB
       │
       ├─ POST /orders ────────────────► OrderHandler → OrderUsecase → OrderRepo + InventoryRepo → DB
       ├─ GET  /orders/:id ────────────► OrderHandler → OrderUsecase → OrderRepo → DB
       │
       ├─ GET  /inventory/:productId ──► InventoryHandler → InventoryUsecase → InventoryRepo → DB
       └─ POST /inventory/:productId/adjust ► InventoryHandler → InventoryUsecase → InventoryRepo → DB
```
