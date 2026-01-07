#!/bin/bash

# VPS管理系统 - 卸载脚本

set -e

GREEN='\033[1;32m'
RED='\033[1;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 检查是否为root用户
if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}请使用root用户运行此脚本${NC}"
    exit 1
fi

echo -e "${YELLOW}准备卸载 VPS 管理系统...${NC}"

# 停止并禁用服务
if systemctl is-active --quiet vps-manager; then
    echo "正在停止服务..."
    systemctl stop vps-manager
fi

if systemctl is-enabled --quiet vps-manager 2>/dev/null; then
    systemctl disable vps-manager
fi

# 删除 systemd 服务文件
if [ -f /etc/systemd/system/vps-manager.service ]; then
    echo "正在删除系统服务..."
    rm -f /etc/systemd/system/vps-manager.service
    systemctl daemon-reload
fi

# 询问是否保留数据
echo ""
read -p "是否保留用户数据？(y/n，默认n): " keep_data
keep_data=${keep_data:-n}

if [ "$keep_data" = "y" ] || [ "$keep_data" = "Y" ]; then
    # 备份数据
    if [ -d /opt/vps-manager/data ]; then
        backup_dir="/root/vps-manager-backup-$(date +%Y%m%d_%H%M%S)"
        echo "正在备份数据到 $backup_dir ..."
        mkdir -p "$backup_dir"
        cp -r /opt/vps-manager/data "$backup_dir/"
        echo -e "${GREEN}数据已备份到: $backup_dir${NC}"
    fi
fi

# 删除安装目录
if [ -d /opt/vps-manager ]; then
    echo "正在删除程序文件..."
    rm -rf /opt/vps-manager
fi

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  VPS 管理系统已成功卸载！${NC}"
echo -e "${GREEN}========================================${NC}"

if [ "$keep_data" = "y" ] || [ "$keep_data" = "Y" ]; then
    echo ""
    echo -e "数据备份位置: ${GREEN}$backup_dir${NC}"
fi

echo ""
