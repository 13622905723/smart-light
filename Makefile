# 项目基本信息
APP_NAME := smart-light
BUILD_DIR := .

# 默认目标
.PHONY: all
all: build run-nohup

# 编译应用
.PHONY: build
build:
	go build -o $(BUILD_DIR)/$(APP_NAME) cmd/dev/main.go

# 运行应用main.go
.PHONY: run
run:
	go run cmd/dev/main.go

#执行nohup
.PHONY: run-nohup
run-nohup:
	nohup ./$(APP_NAME) > $(APP_NAME).log 2>&1 &

# 清理编译文件
.PHONY: clean
clean:
	rm -rf $(BUILD_DIR)/$(APP_NAME)

# 安装依赖
.PHONY: deps
deps:
	go mod tidy

# 格式化代码
.PHONY: fmt
fmt:
	go fmt ./...

# 运行测试
.PHONY: test
test:
	go test ./...

# 生成二进制（适配 Linux）
.PHONY: release-linux
release-linux:
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-linux main.go
