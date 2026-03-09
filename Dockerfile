FROM golang:1.21-alpine AS builder

# 安装编译依赖
RUN apk add --no-cache build-base git

# 复制源代码
WORKDIR /app
COPY . .

# 根据目标平台设置环境变量
ARG TARGETOS
ARG TARGETARCH
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o Yearning-go

# 最终镜像
FROM alpine:3.20.2

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk update  \
    && apk add --no-cache ca-certificates bash tree tzdata libc6-compat dumb-init \
    && cp -rf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

COPY --from=builder /app/Yearning-go /opt/
COPY --from=builder /app/conf.toml /opt/

WORKDIR /opt

EXPOSE 8000

ENTRYPOINT ["/usr/bin/dumb-init", "--"]
CMD ["bash", "-c", "/opt/Yearning-go run"]