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

# 版本信息
VERSION="1.0.0"
BUILD_TIME=$(date "+%F %T")

# 检测当前系统
detect_os() {
    case "$(uname -s)" in
        Linux*)     echo "linux";;
        Darwin*)    echo "darwin";;
        MINGW*|MSYS*|CYGWIN*) echo "windows";;
        *)          echo "unknown";;
    esac
}

# 检测当前架构
detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64)  echo "amd64";;
        arm64|aarch64) echo "arm64";;
        *)             echo "unknown";;
    esac
}

# 显示使用说明
show_usage() {
    echo -e "${YELLOW}Usage: $0 [options]${NC}"
    echo -e "Options:"
    echo -e "  -p, --platform <platform>    指定构建平台 (默认: 当前平台)"
    echo -e "  -a, --arch <architecture>    指定构建架构 (默认: amd64)"
    echo -e "  -h, --help                   显示帮助信息"
    echo -e "\n支持的平台:"
    echo -e "  - windows (Windows)"
    echo -e "  - linux   (Linux)"
    echo -e "  - darwin  (MacOS)"
    echo -e "\n支持的架构:"
    echo -e "  - amd64   (x86_64)"
    echo -e "  - arm64   (ARM 64位)"
    echo -e "\n示例:"
    echo -e "  $0                           # 构建当前平台的amd64版本"
    echo -e "  $0 -p linux                  # 构建 Linux/amd64"
    echo -e "  $0 -p darwin -a arm64        # 构建 MacOS/ARM64"
}

# 获取默认值（当前系统）
current_os=$(detect_os)
# 强制使用amd64架构，不再使用当前架构
current_arch="amd64"

if [ "$current_os" = "unknown" ]; then
    echo -e "${RED}无法检测当前系统类型${NC}"
    exit 1
fi

# 默认使用当前平台，但强制使用amd64架构
target_os=$current_os
target_arch=$current_arch

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        -p|--platform)
            target_os="$2"
            shift 2
            ;;
        -a|--arch)
            target_arch="$2"
            shift 2
            ;;
        -h|--help)
            show_usage
            exit 0
            ;;
        *)
            echo -e "${RED}未知参数: $1${NC}"
            show_usage
            exit 1
            ;;
    esac
done

# 验证平台
case "$target_os" in
    windows|linux|darwin)
        ;;
    *)
        echo -e "${RED}不支持的平台: $target_os${NC}"
        show_usage
        exit 1
        ;;
esac

# 验证架构
case "$target_arch" in
    amd64|arm64)
        ;;
    *)
        echo -e "${RED}不支持的架构: $target_arch${NC}"
        show_usage
        exit 1
        ;;
esac

# 显示构建信息
echo -e "${YELLOW}Building for platform: ${target_os}/${target_arch}${NC}"
echo -e "${GREEN}注意: 默认使用64位(amd64)架构以避免内存限制问题${NC}"

# 设置网关服务相关变量
SERVICE="game"
OUTPUT_DIR="build"
BINARY_NAME="${SERVICE}"
MAIN_PATH="services/${SERVICE}/cmd/main.go"

# Windows下添加.exe后缀
if [ "$target_os" = "windows" ]; then
    BINARY_NAME="${BINARY_NAME}.exe"
fi

echo -e "${YELLOW}Building ${SERVICE}...${NC}"

# 创建构建目录
mkdir -p "${OUTPUT_DIR}"

# 设置交叉编译环境变量
export GOOS=$target_os
export GOARCH=$target_arch
export CGO_ENABLED=0

# 显示编译环境
echo -e "${YELLOW}编译环境: GOOS=${GOOS}, GOARCH=${GOARCH}, CGO_ENABLED=${CGO_ENABLED}${NC}"

# 构建命令
go build -ldflags "-X main.Version=${VERSION} -X 'main.BuildTime=${BUILD_TIME}'" \
    -o "${OUTPUT_DIR}/${BINARY_NAME}" \
    $MAIN_PATH

# 检查构建结果
if [ $? -eq 0 ]; then
    echo -e "${GREEN}Successfully built ${SERVICE}${NC}"
    
    # 复制配置文件
    if [ -d "services/${SERVICE}/configs" ]; then
        mkdir -p "${OUTPUT_DIR}/configs"
        cp -r "services/${SERVICE}/configs/"* "${OUTPUT_DIR}/configs/"
        echo -e "${GREEN}Copied config files${NC}"
    fi
    # 复制配置文件
    if [ -d "services/${SERVICE}/data" ]; then
        mkdir -p "${OUTPUT_DIR}/data"
        cp -r "services/${SERVICE}/data/"* "${OUTPUT_DIR}/data/"
        echo -e "${GREEN}Copied data files${NC}"
    fi
else
    echo -e "${RED}Failed to build ${SERVICE}${NC}"
    exit 1
fi

# 生成构建信息
cat > "${OUTPUT_DIR}/build_info.txt" << EOF
Build Information
----------------
Version: ${VERSION}
Build Time: ${BUILD_TIME}
Platform: ${target_os}/${target_arch}
Service: ${SERVICE}
EOF

echo -e "${GREEN}Build information saved to ${OUTPUT_DIR}/build_info.txt${NC}"

# 其他平台构建示例（已注释）:
# Linux 版本:     ./scripts/build_game.sh -p linux
# MacOS ARM64:    ./scripts/build_game.sh -p darwin -a arm64 