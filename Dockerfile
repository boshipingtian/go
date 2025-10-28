# 使用官方 Go 镜像作为构建环境
FROM golang:1.25-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制 go mod 文件并下载依赖
COPY go.mod go.sum ./

ENV GOPROXY https://goproxy.cn

RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 go build -o main ./main.go

# 使用轻量级的 alpine 镜像作为运行环境
FROM alpine:3.22.2 AS runtime

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件和配置文件
COPY --from=builder /app/main /app/main

# 设置可执行权限
# 创建配置和数据目录结构
RUN chmod +x /app/main

# 启动命令
ENTRYPOINT ["/app/main"]