# 颜色输出
RED := $(shell echo -e "\e[31m")
GREEN := $(shell echo -e "\e[32m")
YELLOW := $(shell echo -e "\e[33m")
NC := $(shell echo -e "\e[0m")

# 版本信息
VERSION := 1.0.0
BUILD_TIME := $(shell date "+%F %T")

# 检测系统类型
ifeq ($(OS),Windows_NT)
    DETECTED_OS := windows
    BINARY_SUFFIX := .exe
    PROTOC_CHECK := where protoc
else
    DETECTED_OS := $(shell uname -s | tr '[:upper:]' '[:lower:]')
    BINARY_SUFFIX :=
    PROTOC_CHECK := which protoc
endif

# 检测架构
ifeq ($(shell uname -m),x86_64)
    DETECTED_ARCH := amd64
else ifeq ($(shell uname -m),aarch64)
    DETECTED_ARCH := arm64
else
    DETECTED_ARCH := unknown
endif

# Go环境变量
GOPATH := $(shell go env GOPATH)
PROTOC_GEN_GO := $(GOPATH)/bin/protoc-gen-go$(BINARY_SUFFIX)
PROTOC_GEN_GO_GRPC := $(GOPATH)/bin/protoc-gen-go-grpc$(BINARY_SUFFIX)

# 编译选项
LDFLAGS := -X main.Version=$(VERSION) -X 'main.BuildTime=$(BUILD_TIME)'
GOFLAGS := -ldflags "$(LDFLAGS)"

# 默认目标
.PHONY: all
all: proto gateway cdn

# Proto 相关目标
.PHONY: proto proto-deps
proto: proto-deps
	@echo "$(YELLOW)Generating protobuf code...$(NC)"
	@for service in services/*/; do \
		if [ -d "$${service}api/proto" ]; then \
			echo "Processing service: $${service}"; \
			mkdir -p "$${service}internal/pb"; \
			if [ "$${service}" = "services/gateway/" ]; then \
				mkdir -p "services/game/internal/pb"; \
				find "$${service}api/proto" -name "*.proto" -type f -exec protoc \
					--proto_path="$${service}api/proto" \
					--go_out="$${service}internal/pb" \
					--go_opt=paths=source_relative \
					--go-grpc_out="$${service}internal/pb" \
					--go-grpc_opt=paths=source_relative \
					--plugin=protoc-gen-go="$(PROTOC_GEN_GO)" \
					--plugin=protoc-gen-go-grpc="$(PROTOC_GEN_GO_GRPC)" \
					--go_out="services/game/internal/pb" \
					--go-grpc_out="services/game/internal/pb" \
					{} \;; \
			else \
				find "$${service}api/proto" -name "*.proto" -type f -exec protoc \
					--proto_path="$${service}api/proto" \
					--go_out="$${service}internal/pb" \
					--go_opt=paths=source_relative \
					--go-grpc_out="$${service}internal/pb" \
					--go-grpc_opt=paths=source_relative \
					--plugin=protoc-gen-go="$(PROTOC_GEN_GO)" \
					--plugin=protoc-gen-go-grpc="$(PROTOC_GEN_GO_GRPC)" \
					{} \;; \
			fi; \
		fi; \
	done
	@echo "$(GREEN)All protobuf code generated successfully$(NC)"

proto-deps:
	@echo "$(YELLOW)Checking protoc dependencies...$(NC)"
	@if ! $(PROTOC_CHECK) >/dev/null 2>&1; then \
		echo "$(RED)Error: protoc command not found$(NC)"; \
		echo "Please install protobuf compiler:"; \
		echo "Windows: scoop install protobuf"; \
		echo "macOS: brew install protobuf"; \
		echo "Linux: apt-get install protobuf-compiler"; \
		exit 1; \
	fi
	@if [ ! -f "$(PROTOC_GEN_GO)" ]; then \
		echo "$(YELLOW)Installing protoc-gen-go...$(NC)"; \
		go install google.golang.org/protobuf/cmd/protoc-gen-go@latest; \
	fi
	@if [ ! -f "$(PROTOC_GEN_GO_GRPC)" ]; then \
		echo "$(YELLOW)Installing protoc-gen-go-grpc...$(NC)"; \
		go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest; \
	fi

# Gateway 服务
.PHONY: gateway
gateway: proto
	@echo "$(YELLOW)Building gateway...$(NC)"
	@mkdir -p build
	@GOOS=$(DETECTED_OS) GOARCH=$(DETECTED_ARCH) CGO_ENABLED=0 \
		go build $(GOFLAGS) -o build/gateway$(BINARY_SUFFIX) ./services/gateway/cmd/main.go
	@if [ -d "services/gateway/configs" ]; then \
		mkdir -p build/configs; \
		cp -r services/gateway/configs/* build/configs/; \
		echo "$(GREEN)Config files copied$(NC)"; \
	fi
	@echo "$(GREEN)Gateway service built successfully$(NC)"
	@echo "Build Information" > build/build_info.txt
	@echo "----------------" >> build/build_info.txt
	@echo "Version: $(VERSION)" >> build/build_info.txt
	@echo "Build Time: $(BUILD_TIME)" >> build/build_info.txt
	@echo "Platform: $(DETECTED_OS)/$(DETECTED_ARCH)" >> build/build_info.txt
	@echo "Service: gateway" >> build/build_info.txt

# CDN 服务
.PHONY: cdn
cdn: proto
	@echo "$(YELLOW)Building CDN service...$(NC)"
	@mkdir -p build
	@GOOS=$(DETECTED_OS) GOARCH=$(DETECTED_ARCH) CGO_ENABLED=0 \
		go build $(GOFLAGS) -o build/cdn$(BINARY_SUFFIX) ./services/cdn/cmd/main.go
	@if [ -d "services/cdn/configs" ]; then \
		mkdir -p build/configs; \
		cp -r services/cdn/configs/* build/configs/; \
		echo "$(GREEN)Config files copied$(NC)"; \
	fi
	@echo "$(GREEN)CDN service built successfully$(NC)"
	@echo "Build Information" > build/build_info.txt
	@echo "----------------" >> build/build_info.txt
	@echo "Version: $(VERSION)" >> build/build_info.txt
	@echo "Build Time: $(BUILD_TIME)" >> build/build_info.txt
	@echo "Platform: $(DETECTED_OS)/$(DETECTED_ARCH)" >> build/build_info.txt
	@echo "Service: cdn" >> build/build_info.txt

# 清理
.PHONY: clean
clean:
	@echo "$(YELLOW)Cleaning build artifacts...$(NC)"
	@rm -rf build/*
	@rm -rf services/*/internal/pb/*
	@echo "$(GREEN)Clean completed$(NC)"

# 帮助信息
.PHONY: help
help:
	@echo "$(YELLOW)Available targets:$(NC)"
	@echo "  all       - Build all services (default)"
	@echo "  proto     - Generate protobuf code"
	@echo "  gateway   - Build gateway service"
	@echo "  cdn       - Build CDN service"
	@echo "  clean     - Clean build artifacts"
	@echo "  help      - Show this help message"
	@echo ""
	@echo "$(YELLOW)Examples:$(NC)"
	@echo "  make              # Build all services"
	@echo "  make gateway      # Build gateway service only"
	@echo "  make clean        # Clean build artifacts" 