# VPS 管理系统 - 快速开始

## 5分钟快速上手

### 1. 编译运行

```bash
# 进入项目目录
cd C:\Users\Administrator\Desktop\vps

# 编译
go build -o vps-manager.exe

# 运行
./vps-manager.exe
```

输出：
```
VPS管理系统启动在 http://localhost:8080
数据保存在: C:\Users\[用户名]\.vps-manager
```

### 2. 打开Web界面

在浏览器访问: http://localhost:8080

### 3. 添加第一个VPS

1. 点击"+ 添加VPS"按钮
2. 填写信息：
   - 名称：My VPS
   - 成本：10.99
   - 货币：USD
   - URL：https://myvps.com
3. 选择到期方式：
   - ✅ 固定到期日期：2025-12-31
   - 或 ✅ 每月到期日：15
4. 点击"保存"

### 4. 查看VPS列表

VPS卡片会显示：
- VPS名称和成本
- 到期日期和剩余天数
- 编辑、删除按钮

颜色标示：
- 🔴 红色：3天内到期
- 🟡 黄色：3-7天内到期
- ⚪ 灰色：7天后到期

### 5. 配置Telegram通知（可选）

#### 第一步：创建Telegram Bot

1. 在Telegram中搜索 @BotFather
2. 发送 `/newbot` 命令
3. 按提示创建Bot，获得 **Bot Token**

#### 第二步：获取Chat ID

1. 创建一个群组或私聊
2. 将Bot添加到群组中
3. 向Bot发送任何消息
4. 访问: `https://api.telegram.org/bot<YOUR_BOT_TOKEN>/getUpdates`
5. 查看返回的JSON，找到 `"id"` 字段，这就是 **Chat ID**

#### 第三步：配置系统

通过API保存配置：

```bash
curl -X POST http://localhost:8080/api/config/save \
  -H "Content-Type: application/json" \
  -d '{
    "telegramEnabled": true,
    "telegramChatId": "123456789",
    "telegramBotToken": "1234567890:ABCDefghijklmnopqrstuvwxyzABCDefg",
    "reminderDay": 3
  }'
```

#### 第四步：测试通知

```bash
curl -X POST http://localhost:8080/api/config/test-telegram
```

您应该在Telegram中收到一条测试消息。

## 常见操作

### 编辑VPS信息

```bash
curl -X PUT "http://localhost:8080/api/vps/update?id=vps_xxxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "新名称",
    "cost": 15.99
  }'
```

### 检查即将到期的VPS

```bash
curl "http://localhost:8080/api/reminders?days=3"
```

返回示例：
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "vpsId": "vps_1704700000000",
      "name": "My VPS",
      "daysLeft": 2,
      "expireDate": "2025-12-29",
      "cost": 10.99,
      "currency": "USD",
      "url": "https://myvps.com"
    }
  ]
}
```

### 删除VPS

```bash
curl -X DELETE "http://localhost:8080/api/vps/delete?id=vps_xxxx"
```

## 数据位置

所有VPS数据和配置保存在：

```
~/.vps-manager/
├── vps.json        # VPS列表
└── config.json     # Telegram配置
```

Windows用户的实际路径：
```
C:\Users\[用户名]\.vps-manager\
```

## 到期日期模式详解

### 固定日期模式
- 适用于：有明确续费日期的VPS
- 示例：2025-12-31
- 提醒：2025-12-28开始提醒（提前3天）

### 每月日期模式
- 适用于：按月计费的VPS（如Vultr、Linode）
- 示例：每月15号到期
- 逻辑：系统会自动计算下一个15号
- 当前日期 > 15号时，显示下月15号

## 故障排除

### Web界面无法访问

检查是否有其他程序占用8080端口：
```bash
netstat -ano | findstr :8080
```

### 数据未保存

检查数据目录权限：
```bash
dir %USERPROFILE%\.vps-manager\
```

### Telegram通知不工作

1. 检查Bot Token是否正确
2. 检查Chat ID是否正确
3. 运行测试：`curl -X POST http://localhost:8080/api/config/test-telegram`
4. 查看错误信息

## 项目文件结构

```
vps-manager/
├── main.go                          # 程序入口，Web服务器配置
├── go.mod                           # Go模块配置
├── README.md                        # 完整文档
├── QUICKSTART.md                    # 本文件
│
├── models/
│   └── models.go                    # 数据结构体定义
│
├── storage/
│   └── storage.go                   # JSON存储实现
│
├── service/
│   ├── vps_service.go               # VPS业务逻辑
│   └── notification_service.go      # Telegram通知逻辑
│
├── handler/
│   └── handler.go                   # HTTP API处理器
│
└── vps-manager.exe                  # 编译后的可执行文件
```

## 下一步

- [ ] 定时自动检查并发送提醒
- [ ] 集成钉钉或邮件通知
- [ ] 导出费用报表
- [ ] 多用户支持
- [ ] 数据库存储

## 需要帮助？

查看完整文档：`README.md`
