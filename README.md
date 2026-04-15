# Todo REST API (Go + Gin)

簡單版 Todo CRUD API，資料存在 memory（重啟即清空），用 `docker-compose` 跑起來做 demo。

## 啟動

```bash
docker compose up --build
```

API 預設在 `http://localhost:8080`。

## CRUD 測試

### 1) 建立 Todo

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk","done":false}'
```

### 2) 取得全部 Todo

```bash
curl http://localhost:8080/todos
```

### 3) 取得單一 Todo

```bash
curl http://localhost:8080/todos/1
```

### 4) 更新 Todo

```bash
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk and bread","done":true}'
```

### 5) 刪除 Todo

```bash
curl -X DELETE http://localhost:8080/todos/1
```

## 回應格式

成功與失敗都使用：

```json
{
  "message": "...",
  "data": {}
}
```
