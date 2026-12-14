# 构建阶段
# # 使用官方轻量级 alpine 镜像作为构建环境 (根据你的 Go 版本修改标签，如 1.22)
FROM golang:1.24.13-alpine AS builder

# # 设置环境变量：
# # 开启 Go modules，关闭 CGO 以实现纯静态编译（适配小体积运行镜像），设置目标系统和架构
# ENV GO111MODULE=on \
#     CGO_ENABLED=0 \
#     GOOS=linux \
#     GOARCH=amd64

# # 设置工作目录
# WORKDIR /build

# # 优化缓存：先复制 go.mod 和 go.sum 并下载依赖
# # 只要依赖不改变，Docker 就会使用缓存，大幅加快后续构建速度
# COPY go.mod go.sum ./
# RUN go mod download

# # 复制整个项目源码到工作目录
# COPY . .

# # 编译 Go 项目
# # -ldflags="-w -s" 用于移除调试信息和符号表，进一步减小编译后的二进制文件体积
# RUN go build -ldflags="-w -s" -o main .

# # 运行阶段
# # 使用最小的 alpine 镜像作为最终运行环境
# # 如果完全不需要系统工具，也可以替换为 FROM scratch (空白镜像)
# FROM alpine:latest

# # 安装基础的 CA 证书（如果你的服务需要发起 HTTPS 请求）和时区数据
# RUN apk --no-cache add ca-certificates tzdata

# # 设置时区为台北时间
# ENV TZ=Asia/Taipei

# # 设置运行阶段的工作目录
# WORKDIR /app

# # 从 builder 阶段复制编译好的二进制文件 (main) 到当前目录
# COPY --from=builder /build/main .

# # (可选) 如果你的项目需要读取配置文件或模板，请在这里把它们也复制过来
# # COPY --from=builder /build/config/ ./config/

# # 声明你的应用内部监听的端口 (假设你的 Go 程序跑在 8080 端口)
# EXPOSE 8080

# # 启动你的应用
# CMD ["./main"]
