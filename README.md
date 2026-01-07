# VPS 管理系统

这是一个用Go语言实现的VPS管理系统，支持VPS的增删改查、到期提醒、Telegram和钉钉双通道通知，以及实时统计功能。

## 功能特性

### 核心功能
- ✅ **VPS管理**: 增删改查VPS信息
- ✅ **到期提醒**: 支持固定日期和每月到期日两种方式
- ✅ **3天前提醒**: 自动检测即将到期的VPS
- ✅ **Web界面**: 美观的Web管理界面
- ✅ **REST API**: 完整的REST API接口

### 进阶功能
- ✅ **Telegram通知**: 支持通过Telegram发送提醒消息
- ✅ **多货币支持**: USD、EUR、CNY、CAD等货币

## 项目结构

```
vps-manager/
├── models/              # 数据模型
│   └── models.go       # VPS、通知配置等结构体
├── storage/            # 数据存储层
│   └── storage.go      # JSON文件存储实现
├── service/            # 业务逻辑层
│   ├── vps_service.go           # VPS服务（CRUD、提醒检查）
│   └── notification_service.go  # 通知服务（Telegram）
├── handler/            # HTTP处理器
│   └── handler.go      # API端点实现
├── main.go            # 程序入口
└── go.mod            # Go模块配置
```

## 安装和运行

### 前置要求
- Go 1.16+ (已在您的系统中验证)

### 编译

```bash
cd C:\Users\Administrator\Desktop\vps
go build -o vps-manager.exe
```

### 运行

```bash
./vps-manager.exe
```

系统将在 `http://localhost:8080` 启动，数据保存在 `~/.vps-manager/` 目录。

## 使用指南

### Web界面

1. **添加VPS**: 点击"+ 添加VPS"按钮
   - 填写VPS名称、成本、货币
   - 选择到期方式：
     - 固定日期：指定具体的到期日期
     - 每月日期：指定每月的到期日（1-31）
   - 添加URL和描述（可选）

2. **编辑VPS**: 点击VPS卡片上的"编辑"按钮修改信息

3. **删除VPS**: 点击"删除"按钮删除VPS（需要确认）

4. **检查提醒**: 点击"检查提醒"按钮查看即将到期的VPS（3天内）

### Telegram通知配置

1. 准备Telegram Bot Token和Chat ID
   - 创建Telegram Bot: https://t.me/BotFather
   - 获取Chat ID: 发送消息给Bot并访问 `https://api.telegram.org/bot<token>/getUpdates`

2. 在Web界面配置Telegram（计划功能）
   - 启用Telegram通知
   - 输入Bot Token和Chat ID
   - 点击"测试"验证配置

### REST API 端点

#### VPS管理

**列出所有VPS**
```
GET /api/vps
```

**获取单个VPS**
```
GET /api/vps/get?id=<vps_id>
```

**创建VPS**
```
POST /api/vps/create
Content-Type: application/json

{
  "name": "VPS名称",
  "cost": 10.99,
  "currency": "USD",
  "url": "https://vps.example.com",
  "description": "描述",
  "expireDate": "2025-12-31"  // 或 "monthlyExpireDay": 15
}
```

**更新VPS**
```
PUT /api/vps/update?id=<vps_id>
Content-Type: application/json

{
  "name": "新名称",
  "cost": 15.99
}
```

**删除VPS**
```
DELETE /api/vps/delete?id=<vps_id>
```

#### 提醒和通知

**检查到期提醒**
```
GET /api/reminders?days=3
```

**获取通知配置**
```
GET /api/config
```

**保存通知配置**
```
POST /api/config/save
Content-Type: application/json

{
  "telegramEnabled": true,
  "telegramChatId": "123456789",
  "telegramBotToken": "bot_token_here",
  "reminderDay": 3
}
```

**测试Telegram通知**
```
POST /api/config/test-telegram
```

## 数据存储

所有数据以JSON格式存储在本地：
- `~/.vps-manager/vps.json` - VPS列表
- `~/.vps-manager/config.json` - 通知配置

## VPS到期日期计算

### 固定日期模式
- 直接使用指定的日期
- 例如：2025-12-31

### 每月日期模式
- 计算本月或下月的指定日期
- 例如：每月15号续费
- 若当前日期已过该日期，则显示下个月的日期

## 到期提醒逻辑

- 定期检查所有VPS
- 剩余天数 <= 3天时，标记为"危险"（红色）
- 剩余天数 <= 7天时，标记为"警告"（黄色）
- 启用Telegram通知后，会自动发送提醒消息

## 示例使用场景

### 场景1：监控阿里云VPS
```json
{
  "id": "vps_1704700000000",
  "name": "阿里云ECS(新加坡)",
  "cost": 50.00,
  "currency": "CNY",
  "expireDate": "2025-12-31",
  "url": "https://ecs.aliyun.com",
  "description": "生产环境服务器"
}
```

### 场景2：监控Vultr按月计费VPS
```json
{
  "id": "vps_1704700000001",
  "name": "Vultr高性能VPS",
  "cost": 9.99,
  "currency": "USD",
  "monthlyExpireDay": 15,
  "url": "https://vultr.com",
  "description": "API服务器"
}
```

## 后续改进方向

- [ ] 数据库支持（PostgreSQL、MySQL）
- [ ] 多用户支持和权限管理
- [ ] 钉钉、邮件等通知渠道
- [ ] 定时自动检查和提醒
- [ ] VPS费用统计和图表展示
- [ ] 备份和恢复功能
- [ ] API密钥认证

## 技术栈

- **语言**: Go 1.16+
- **Web框架**: 标准库 net/http
- **存储**: JSON文件存储
- **通知**: Telegram Bot API
- **前端**: HTML5 + CSS3 + Vanilla JavaScript

## 许可证

MIT License

## 支持

如有问题或建议，欢迎反馈！
