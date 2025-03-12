#!/bin/bash

# 获取脚本的真实路径（处理软链接）
SCRIPT_PATH=$(readlink -f "$0")
# 获取脚本所在目录
SCRIPT_DIR=$(dirname "$SCRIPT_PATH")
# 切换到项目根目录（脚本目录的上一级）
PROJECT_ROOT="${SCRIPT_DIR}/.."
cd "${PROJECT_ROOT}" || {
    echo -e "${RED}Failed to change to project root directory: ${PROJECT_ROOT}${NC}"
    exit 1
}

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查脚本执行权限
check_executable() {
    local script=$1
    if [ ! -x "$script" ]; then
        echo -e "${YELLOW}Adding execute permission to $script${NC}"
        chmod +x "$script"
    fi
}

# 执行构建脚本
build_service() {
    local script=$1
    local service=$2
    
    echo -e "${YELLOW}=== Building ${service} ===${NC}"
    check_executable "$script"
    
    if $script; then
        echo -e "${GREEN}=== ${service} build completed ===${NC}"
    else
        echo -e "${RED}=== ${service} build failed ===${NC}"
        exit 1
    fi
}

# 创建构建信息目录
mkdir -p build

# 构建所有服务
build_service "${SCRIPT_DIR}/build_cdn.sh" "CDN Service"
build_service "${SCRIPT_DIR}/build_game.sh" "Game Service"

echo -e "${GREEN}=== 所有编译命令执行完毕 ===${NC}" 