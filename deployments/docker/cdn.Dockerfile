# 构建阶段
FROM golang:1.23-alpine AS builder

# 设置工作目录
WORKDIR /build

# 设置 Go 代理为国内镜像
ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on

# 安装必要的工具
RUN apk add --no-cache git

# 先复制整个项目结构，确保 go.work 可以正确工作
COPY . .

# 进入 CDN 服务目录
WORKDIR /build/services/cdn

# 下载依赖
RUN go mod download

# 编译
RUN go build -o cdn-service ./cmd/main.go

# 运行阶段
FROM alpine:latest

# 设置工作目录
WORKDIR /app

# 创建必要的目录
RUN mkdir -p configs && chmod -R 755 configs

# 只复制必要的文件
COPY --from=builder /build/services/cdn/cdn-service .
COPY --from=builder /build/services/cdn/configs/cdn.yaml ./configs/

EXPOSE 8080

CMD ["./cdn-service"] 