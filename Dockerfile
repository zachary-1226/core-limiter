# 使用官方提供的轻量级 Go 环境作为基础镜像
FROM golang:1.20-alpine

# 设置工作目录
WORKDIR /app

# 安装必要的系统工具（如 git, build-base，确保可以进行测试及编译）
RUN apk add --no-cache git build-base

# 先将 go.mod 等文件拷贝到容器中缓存依赖
COPY go.mod ./

# 下载依赖（对于本地无外部依赖的项目，此步骤仍是个良好习惯）
RUN go mod download

# 拷贝项目的全部文件至 /app 目录下，包括测试环境可能依赖的 .git 历史
COPY . .

# 编译测试入口主应用到二进制程序
RUN go build -o /app/core_limiter cmd/main_app/main.go

# 默认运行启动核心应用
CMD ["/app/core_limiter"]
