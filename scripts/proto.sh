#!/bin/bash

# 获取操作系统类型
OS=$(go env GOOS)
echo "当前操作系统: $OS"

# 检查 protoc 命令是否存在
if [ "$OS" = "windows" ]; then
    PROTOC_PATH=$(where protoc 2>/dev/null)
else
    PROTOC_PATH=$(which protoc 2>/dev/null)
fi

if [ -z "$PROTOC_PATH" ]; then
    echo "错误: protoc 命令未找到"
    echo "请确保已安装 protobuf 编译器且已添加到 PATH 环境变量中"
    echo "安装指南:"
    echo "Windows: scoop install protobuf 或访问 https://github.com/protocolbuffers/protobuf/releases"
    echo "macOS: brew install protobuf"
    echo "Linux: apt-get install protobuf-compiler 或 yum install protobuf-compiler"
    exit 1
fi

# 获取 GOPATH
GO_PATH=$(go env GOPATH)
echo "GOPATH: $GO_PATH"

# 根据操作系统设置可执行文件后缀
EXE_SUFFIX=""
if [ "$OS" = "windows" ]; then
    EXE_SUFFIX=".exe"
fi

# 设置 protoc 插件路径
PROTOC_GEN_GO="${GO_PATH}/bin/protoc-gen-go${EXE_SUFFIX}"
PROTOC_GEN_GO_GRPC="${GO_PATH}/bin/protoc-gen-go-grpc${EXE_SUFFIX}"

# 检查并安装必要的 protoc 插件
install_plugin() {
    local plugin_name=$1
    local install_cmd=$2
    local plugin_path=$3

    if [ ! -f "${plugin_path}" ]; then
        echo "${plugin_name} 插件未找到，正在安装..."
        eval "${install_cmd}"
        if [ $? -ne 0 ]; then
            echo "错误: ${plugin_name} 安装失败"
            exit 1
        fi
        echo "${plugin_name} 安装成功"
    else
        echo "✓ ${plugin_name} 已安装"
    fi
}

# 安装必要的插件
install_plugin \
    "protoc-gen-go" \
    "go install google.golang.org/protobuf/cmd/protoc-gen-go@latest" \
    "${PROTOC_GEN_GO}"

install_plugin \
    "protoc-gen-go-grpc" \
    "go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest" \
    "${PROTOC_GEN_GO_GRPC}"

# 检查 protoc 是否支持 C#
if [ "$OS" = "windows" ]; then
    # 检查 protoc 是否支持 C#
    if ! protoc --help | grep -q "csharp_out"; then
        echo "错误: protoc 不支持 C# 代码生成"
        echo "请确保已正确安装 protoc 和 C# 支持"
        echo "可以从 https://github.com/protocolbuffers/protobuf/releases 下载完整的 protoc 包"
        exit 1
    else
        echo "✓ protoc C# 支持已安装"
    fi
fi

# 获取脚本所在目录的绝对路径
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# 切换到项目根目录
cd "${PROJECT_ROOT}" || exit 1
echo "工作目录: $(pwd)"

# 清理和创建输出目录
clean_and_create_output() {
    local service=$1
    local pb_dir="${service}internal/pb"
    
    if [ -d "${pb_dir}" ]; then
        echo "清理旧的 pb 文件..."
        rm -rf "${pb_dir:?}"/*
    fi
    mkdir -p "${pb_dir}"
}

# 编译 proto 文件
compile_proto() {
    local service=$1
    local proto_dir="${service}api/proto"
    local pb_dir="${service}internal/pb"
    # 修改C#输出目录路径
    local csharp_out_dir="$(dirname "${PROJECT_ROOT}")/client/Scripts/Game/Network/Proto"

    echo "编译 ${proto_dir} 中的 proto 文件..."
    
    # 确保C#输出目录存在
    mkdir -p "${csharp_out_dir}"
    
    if [ "$OS" = "windows" ]; then
        # Windows 环境
        find "${proto_dir}" -name "*.proto" -type f -print0 | 
        while IFS= read -r -d '' proto_file; do
            # 生成Go代码
            protoc \
                --proto_path="${proto_dir}" \
                --proto_path="/usr/local/include" \
                --go_out="${pb_dir}" \
                --go_opt=paths=source_relative \
                "${proto_file}"
            
            # 生成C#代码
            protoc \
                --proto_path="${proto_dir}" \
                --proto_path="/usr/local/include" \
                --csharp_out="${csharp_out_dir}" \
                "${proto_file}"
        done
    else
        # Unix-like 环境
        find "${proto_dir}" -name "*.proto" -type f -exec bash -c '
            # 生成Go代码
            protoc \
                --proto_path="'"${proto_dir}"'" \
                --go_out="'"${pb_dir}"'" \
                --go_opt=paths=source_relative \
                --go-grpc_out="'"${pb_dir}"'" \
                --go-grpc_opt=paths=source_relative \
                --plugin=protoc-gen-go="'"${PROTOC_GEN_GO}"'" \
                --plugin=protoc-gen-go-grpc="'"${PROTOC_GEN_GO_GRPC}"'" \
                "{}"
            
            # 生成C#代码
            protoc \
                --proto_path="'"${proto_dir}"'" \
                --csharp_out="'"${csharp_out_dir}"'" \
                "{}"
        ' \;
    fi

    if [ $? -eq 0 ]; then
        echo "✓ ${service} proto 文件生成成功"
    else
        echo "✗ ${service} proto 文件生成失败"
        exit 1
    fi
}

# 遍历所有服务目录
for service in services/*/; do
    if [ -d "${service}api/proto" ]; then
        echo "处理 ${service} 服务..."
        clean_and_create_output "${service}"
        compile_proto "${service}"
    fi
done

echo "所有 protobuf 代码生成完成"