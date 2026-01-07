# VPS 管理系统 API 文档

## 基础URL

```
http://localhost:8080
```

## 请求格式

所有API请求需要设置Header：
```
Content-Type: application/json
```

## 响应格式

所有响应都遵循统一格式：

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

- `code`: HTTP状态码 (200, 201, 400, 404, 500)
- `message`: 响应消息
- `data`: 返回的数据（可选）

## VPS管理 API

### 1. 列出所有VPS

**请求**
```
GET /api/vps
```

**响应示例**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": "vps_1704700000000",
      "name": "Aliyun ECS",
      "cost": 50.0,
      "currency": "CNY",
      "expireDate": "2025-12-31",
      "monthlyExpireDay": null,
      "url": "https://ecs.aliyun.com",
      "description": "Production server",
      "createdAt": "2024-01-08T10:30:00Z",
      "updatedAt": "2024-01-08T10:30:00Z"
    }
  ]
}
```

---

### 2. 获取单个VPS

**请求**
```
GET /api/vps/get?id={vps_id}
```

**参数**
- `id` (required): VPS ID

**响应示例**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "vps_1704700000000",
    "name": "Aliyun ECS",
    "cost": 50.0,
    "currency": "CNY",
    "expireDate": "2025-12-31",
    "monthlyExpireDay": null,
    "url": "https://ecs.aliyun.com",
    "description": "Production server",
    "createdAt": "2024-01-08T10:30:00Z",
    "updatedAt": "2024-01-08T10:30:00Z"
  }
}
```

**错误响应**
```json
{
  "code": 404,
  "message": "VPS xxx 不存在"
}
```

---

### 3. 创建VPS

**请求**
```
POST /api/vps/create
Content-Type: application/json
```

**请求体**
```json
{
  "name": "My VPS",
  "cost": 9.99,
  "currency": "USD",
  "url": "https://myvps.com",
  "description": "Test server",
  "expireDate": "2025-12-31"
}
```

或使用月度到期日：
```json
{
  "name": "Vultr VPS",
  "cost": 9.99,
  "currency": "USD",
  "url": "https://vultr.com",
  "monthlyExpireDay": 15
}
```

**参数说明**
- `name` (required): VPS名称
- `cost` (required): 费用（必须 > 0）
- `currency` (optional): 货币代码 (USD, EUR, CNY, CAD) 默认USD
- `url` (optional): VPS访问URL
- `description` (optional): 描述信息
- `expireDate` (optional): 到期日期 (YYYY-MM-DD)
- `monthlyExpireDay` (optional): 每月到期日 (1-31)

**注意**: `expireDate` 和 `monthlyExpireDay` 必须设置其中之一，不能同时设置两个

**响应示例**
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": "vps_1704700123456",
    "name": "My VPS",
    "cost": 9.99,
    "currency": "USD",
    "expireDate": "2025-12-31",
    "monthlyExpireDay": null,
    "url": "https://myvps.com",
    "description": "Test server",
    "createdAt": "2024-01-08T10:35:00Z",
    "updatedAt": "2024-01-08T10:35:00Z"
  }
}
```

**错误响应**
```json
{
  "code": 400,
  "message": "VPS名称不能为空"
}
```

---

### 4. 更新VPS

**请求**
```
PUT /api/vps/update?id={vps_id}
Content-Type: application/json
```

**参数**
- `id` (required): VPS ID

**请求体** (所有字段都是可选的)
```json
{
  "name": "New Name",
  "cost": 15.99,
  "currency": "EUR",
  "url": "https://newurl.com",
  "description": "Updated description",
  "expireDate": "2026-01-15"
}
```

**响应示例**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "vps_1704700000000",
    "name": "New Name",
    "cost": 15.99,
    "currency": "EUR",
    "expireDate": "2026-01-15",
    "monthlyExpireDay": null,
    "url": "https://newurl.com",
    "description": "Updated description",
    "createdAt": "2024-01-08T10:30:00Z",
    "updatedAt": "2024-01-08T10:40:00Z"
  }
}
```

---

### 5. 删除VPS

**请求**
```
DELETE /api/vps/delete?id={vps_id}
```

**参数**
- `id` (required): VPS ID

**响应示例**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "vps_1704700000000"
  }
}
```

---

## 提醒 API

### 检查到期提醒

**请求**
```
GET /api/reminders?days=3
```

**参数**
- `days` (optional): 提醒天数范围，默认3天

**响应示例**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "vpsId": "vps_1704700000000",
      "name": "Aliyun ECS",
      "daysLeft": 2,
      "expireDate": "2025-12-30",
      "cost": 50.0,
      "currency": "CNY",
      "url": "https://ecs.aliyun.com",
      "checkTime": "2024-01-08T10:45:00Z"
    },
    {
      "vpsId": "vps_1704700000001",
      "name": "Vultr VPS",
      "daysLeft": 0,
      "expireDate": "2025-12-28",
      "cost": 9.99,
      "currency": "USD",
      "url": "https://vultr.com",
      "checkTime": "2024-01-08T10:45:00Z"
    }
  ]
}
```

---

## 通知配置 API

### 1. 获取通知配置

**请求**
```
GET /api/config
```

**响应示例**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "telegram": {
      "enabled": true,
      "chatId": "123456789",
      "botToken": "1234567890:ABCDefghijklmnopqrstuvwxyzABCDefg",
      "reminderDay": 3
    }
  }
}
```

---

### 2. 保存通知配置

**请求**
```
POST /api/config/save
Content-Type: application/json
```

**请求体**
```json
{
  "telegramEnabled": true,
  "telegramChatId": "123456789",
  "telegramBotToken": "1234567890:ABCDefghijklmnopqrstuvwxyzABCDefg",
  "reminderDay": 3
}
```

**参数说明**
- `telegramEnabled`: 是否启用Telegram通知
- `telegramChatId`: Telegram聊天ID
- `telegramBotToken`: Telegram Bot Token
- `reminderDay`: 提醒天数（默认3天）

**响应示例**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "telegram": {
      "enabled": true,
      "chatId": "123456789",
      "botToken": "1234567890:ABCDefghijklmnopqrstuvwxyzABCDefg",
      "reminderDay": 3
    }
  }
}
```

---

### 3. 测试Telegram通知

**请求**
```
POST /api/config/test-telegram
```

**响应示例**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "测试消息已发送"
  }
}
```

**错误响应**
```json
{
  "code": 500,
  "message": "发送失败: Telegram通知未配置"
}
```

---

## 使用示例

### PowerShell 示例

```powershell
# 列出所有VPS
Invoke-WebRequest -Uri "http://localhost:8080/api/vps" -Method Get

# 创建VPS
$body = @{
    name = "Test VPS"
    cost = 10.99
    currency = "USD"
    expireDate = "2025-12-31"
} | ConvertTo-Json

Invoke-WebRequest -Uri "http://localhost:8080/api/vps/create" -Method Post -Body $body -ContentType "application/json"

# 检查提醒
Invoke-WebRequest -Uri "http://localhost:8080/api/reminders?days=3" -Method Get
```

### Bash/curl 示例

```bash
# 列出所有VPS
curl http://localhost:8080/api/vps

# 创建VPS
curl -X POST http://localhost:8080/api/vps/create \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test VPS",
    "cost": 10.99,
    "currency": "USD",
    "expireDate": "2025-12-31"
  }'

# 更新VPS
curl -X PUT "http://localhost:8080/api/vps/update?id=vps_1704700000000" \
  -H "Content-Type: application/json" \
  -d '{"cost": 15.99}'

# 删除VPS
curl -X DELETE "http://localhost:8080/api/vps/delete?id=vps_1704700000000"

# 检查提醒
curl "http://localhost:8080/api/reminders?days=3"

# 配置Telegram
curl -X POST http://localhost:8080/api/config/save \
  -H "Content-Type: application/json" \
  -d '{
    "telegramEnabled": true,
    "telegramChatId": "123456789",
    "telegramBotToken": "bot_token_here",
    "reminderDay": 3
  }'

# 测试Telegram
curl -X POST http://localhost:8080/api/config/test-telegram
```

---

## 错误处理

常见错误代码：

| 代码 | 含义 | 原因 |
|------|------|------|
| 200 | OK | 请求成功 |
| 201 | Created | 资源创建成功 |
| 400 | Bad Request | 请求格式错误或参数不合法 |
| 404 | Not Found | 资源不存在 |
| 405 | Method Not Allowed | 使用了错误的HTTP方法 |
| 500 | Internal Server Error | 服务器内部错误 |

---

## 日期格式

- **日期格式**: YYYY-MM-DD (例如: 2025-12-31)
- **时间戳格式**: RFC3339 (例如: 2024-01-08T10:30:00Z)

---

## 版本信息

- API版本: v1.0
- 最后更新: 2024-01-08
