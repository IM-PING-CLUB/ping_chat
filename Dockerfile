# docker build -t ping_chat-message:1.0.0 .
# docker run --rm -p 8080:8080 \
#   -e JWT_SECRET=your-secret \
#   --name ping_chat-message ping_chat-message:1.0.0

#======================== 1 golang build ========================#
FROM golang:1.25 AS build

ENV GO111MODULE=on \
    GOPROXY=https://goproxy.cn,direct \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    AppRunMode=prod

LABEL maintainer="cyril"

WORKDIR /ping_chat

# 先复制依赖清单，利用 Docker layer cache 加速依赖下载。
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# message 服务入口位于 apps/message/cmd。
RUN mkdir -p /ping_chat/build/bin /ping_chat/build/configs
RUN go build -o /ping_chat/build/bin/message ./apps/message/cmd
RUN cp -r /ping_chat/configs/* /ping_chat/build/configs/

#======================== 2 ubuntu runtime ========================#
FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    AppRunMode=prod \
    TZ=Asia/Shanghai

RUN rm -rf /var/lib/apt/lists/* \
    && apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        net-tools \
        procps \
        tzdata \
    && ln -fs /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && dpkg-reconfigure -f noninteractive tzdata \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /ping_chat/build /var/log/ping_chat

COPY --from=build /ping_chat/build /ping_chat/build

WORKDIR /ping_chat/build

# 容器内默认读取打包进去的 message.yaml。
# 如需替换配置，可挂载文件到 /ping_chat/build/configs/message.yaml。
ENTRYPOINT ["./bin/message"]
CMD ["-cfg", "./configs/message.yaml", "-sid", "1", "-hp", "8080"]

EXPOSE 8080
