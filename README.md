# VPS 管理系统

这是一个用Go语言实现的VPS管理系统，支持VPS的增删改查、到期提醒、Telegram和钉钉双通道通知，以及实时统计功能。

## 功能特性

### 核心功能
- ✅ **VPS管理**: 增删改查VPS信息
- ✅ **到期提醒**: 支持固定日期和每月到期日两种方式
- ✅ **智能提醒**: 自动检测即将到期的VPS（3天、7天提醒）
- ✅ **Web界面**: 美观的Bootstrap 5界面
- ✅ **REST API**: 完整的REST API接口
- ✅ **用户认证**: 登录系统和密码管理

### 进阶功能
- ✅ **双通道通知**: 支持Telegram和钉钉通知
- ✅ **多货币支持**: USD、EUR、CNY、CAD等，支持实时汇率转换
- ✅ **实时统计**: 服务器总数、月度支出统计
- ✅ **汇率API**: 集成Fixer API实时汇率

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

## 快速安装

### Debian/Ubuntu 一键安装

```bash
wget -O install.sh https://raw.githubusercontent.com/woniu336/vps/main/install.sh && chmod +x install.sh && ./install.sh
```

安装完成后：
- 访问地址: `http://你的服务器IP:9527`
- 默认用户名: `admin`
- 默认密码: `admin123`
- 请记得开放 9527 端口！

### 服务管理命令

```bash
# 启动服务
systemctl start vps-manager

# 停止服务
systemctl stop vps-manager

# 重启服务
systemctl restart vps-manager

# 查看状态
systemctl status vps-manager

# 查看日志
journalctl -u vps-manager -f
```

### 卸载

```bash
wget -O uninstall.sh https://raw.githubusercontent.com/woniu336/vps/main/uninstall.sh && chmod +x uninstall.sh && ./uninstall.sh
```

## 手动安装

### 前置要求
- Go 1.16+（仅编译时需要）

### 从源码编译

```bash
# Windows
go build -o vps-manager.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o vps-manager-linux
```

### 运行

```bash
./vps-manager.exe  # Windows
./vps-manager      # Linux
```

系统将在 `http://localhost:9527` 启动（端口可在设置中配置），数据保存在 `./data/` 目录。

## 使用指南

### 首次登录

1. 打开浏览器访问 `http://你的服务器IP:9527`
2. 使用默认凭据登录：
   - 用户名: `admin`
   - 密码: `admin123`
3. 登录后建议立即修改密码（右上角"修改密码"）

### Web界面

1. **添加VPS**: 点击"+ 添加VPS"按钮
   - 填写VPS名称、成本、货币
   - 选择到期方式：
     - 固定日期：指定具体的到期日期
     - 每月日期：指定每月的到期日（1-31）
   - 添加URL和描述（可选）

2. **编辑VPS**: 点击VPS卡片上的"编辑"按钮修改信息

3. **删除VPS**: 点击"删除"按钮删除VPS（需要确认）

4. **检查提醒**: 点击"检查提醒"按钮查看即将到期的VPS（默认3天内）

5. **通知配置**: 点击右上角"设置"按钮
   - 配置Telegram和钉钉通知
   - 配置服务器端口
   - 配置汇率API

### 通知配置

#### Telegram通知

1. 准备Telegram Bot Token和Chat ID：
   - 创建Telegram Bot: 访问 [@BotFather](https://t.me/BotFather)
   - 发送 `/newbot` 并按提示创建机器人
   - 获取 Bot Token
   - 发送消息给你的Bot，然后访问 `https://api.telegram.org/bot<token>/getUpdates` 获取 Chat ID

2. 在Web界面配置：
   - 进入"设置" -> "Telegram通知"
   - 启用Telegram通知
   - 输入Bot Token和Chat ID
   - 设置提醒天数（默认3天）
   - 点击"发送测试消息"验证配置

#### 钉钉通知

1. 准备钉钉机器人Webhook：
   - 在钉钉群中添加自定义机器人
   - 安全设置选择"加签"方式
   - 复制Webhook URL和加签密钥

2. 在Web界面配置：
   - 进入"设置" -> "钉钉通知"
   - 启用钉钉通知
   - 输入Webhook URL和Secret
   - 设置提醒天数
   - 点击"发送测试消息"验证配置

#### 汇率API配置

1. 获取Fixer API密钥：
   - 访问 [Fixer API](https://apilayer.com/marketplace/fixer-api)
   - 注册免费账户（每月100次请求）
   - 获取API密钥

2. 在Web界面配置：
   - 进入"设置" -> "汇率API"
   - 输入API密钥
   - 选择基础货币（默认USD）
   - 设置缓存时长（默认24小时）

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

所有数据以JSON格式存储在 `./data/` 目录：
- `data/vps.json` - VPS列表
- `data/config.json` - 通知配置和系统设置
- `data/users.json` - 用户账户信息
- `data/sessions.json` - 会话数据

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
- [ ] 邮件通知渠道
- [ ] 定时自动检查和提醒（Cron任务）
- [ ] VPS性能监控
- [ ] 批量导入/导出功能
- [ ] API密钥认证
- [ ] Docker部署支持

## 技术栈

- **语言**: Go 1.16+
- **Web框架**: 标准库 net/http
- **存储**: JSON文件存储（线程安全）
- **通知**: Telegram Bot API、钉钉Webhook
- **前端**: Bootstrap 5 + Vanilla JavaScript
- **认证**: Session + bcrypt密码加密
- **汇率**: Fixer API集成

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！

## 支持

如有问题或建议，欢迎在 [GitHub Issues](https://github.com/woniu336/vps/issues) 反馈。

## Star History

如果这个项目对你有帮助，欢迎给个⭐️！
