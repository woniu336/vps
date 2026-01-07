#!/bin/bash

# VPS管理系统 - Debian安装脚本

set -e

GREEN='\033[1;32m'
RED='\033[1;31m'
NC='\033[0m'

# 检查是否为root用户
if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}请使用root用户运行此脚本${NC}"
    exit 1
fi

echo "开始安装 VPS 管理系统..."

# 安装依赖
apt-get update -qq
apt-get install -y wget curl > /dev/null 2>&1

# 创建安装目录
mkdir -p /opt/vps-manager
cd /opt/vps-manager

# 下载二进制文件
echo "正在下载程序..."
wget -q --show-progress https://github.com/woniu336/vps/releases/download/v3.0.0/vps-manager-linux -O vps-manager

# 设置执行权限
chmod +x vps-manager

# 创建数据目录
mkdir -p data

# 创建默认配置文件（如果不存在）
if [ ! -f data/config.json ]; then
    cat > data/config.json << 'EOF'
{
  "server": {
    "port": ":9527"
  },
  "telegram": {
    "enabled": false,
    "botToken": "",
    "chatId": "",
    "reminderDay": 3
  },
  "dingtalk": {
    "enabled": false,
    "webhookUrl": "",
    "secret": "",
    "reminderDay": 3
  },
  "exchange": {
    "apiKey": "",
    "baseCurrency": "USD",
    "cacheDurationHours": 24
  }
}
EOF
fi

# 创建 systemd 服务文件
echo "正在配置系统服务..."
cat > /etc/systemd/system/vps-manager.service << 'EOF'
[Unit]
Description=VPS Management System
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/vps-manager
ExecStart=/opt/vps-manager/vps-manager
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
EOF

# 重载 systemd 并启动服务
systemctl daemon-reload
systemctl enable vps-manager
systemctl start vps-manager

# 等待服务启动
sleep 2

# 检查服务状态
if systemctl is-active --quiet vps-manager; then
    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  VPS 管理系统安装成功！${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo "访问地址: http://$(hostname -I | awk '{print $1}'):9527"
    echo "默认用户名: admin"
    echo "默认密码: admin123"
    echo ""
    echo "常用命令:"
    echo "  启动服务: systemctl start vps-manager"
    echo "  停止服务: systemctl stop vps-manager"
    echo "  重启服务: systemctl restart vps-manager"
    echo "  查看状态: systemctl status vps-manager"
    echo "  查看日志: journalctl -u vps-manager -f"
    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  请确保防火墙已开放 9527 端口！${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo "开放端口命令（根据防火墙类型选择）："
    echo "  UFW:        ufw allow 9527/tcp"
    echo "  firewalld:  firewall-cmd --permanent --add-port=9527/tcp && firewall-cmd --reload"
    echo "  iptables:   iptables -A INPUT -p tcp --dport 9527 -j ACCEPT"
else
    echo -e "${RED}服务启动失败，请检查日志: journalctl -u vps-manager -n 50${NC}"
    exit 1
fi
