# 修复前故障复现（Docker）

## 项目与标准命令
SkyRoute 是一个 Go HTTP 服务，默认监听 `:18080`。本次在 Docker 当前平台 `linux/arm64` 复现。

构建镜像：
```sh
docker build -f benzhi.Dockerfile -t skyroute-bug-025 .
```

启动服务：
```sh
docker run --rm -p 18080:18080 -e SKYROUTE_ADDR=:18080 skyroute-bug-025 go run ./cmd/skyroute
```

## 环境构建与编译
上述镜像构建完成，构建阶段的 `RUN go build ./...` 成功退出。服务启动后执行：
```sh
curl -i http://127.0.0.1:18080/healthz
```
得到：
```text
HTTP/1.1 200 OK
Content-Type: application/json

{"status":"ok"}
```

## 故障触发步骤
先注册一个站点：
```sh
curl -i -X POST http://127.0.0.1:18080/api/sites \
  -H 'Content-Type: application/json' \
  --data '{"id":"site-conflict","name":"Conflict Site","latitude":35,"longitude":139,"instruments":["camera"]}'
```
首次请求返回 `201 Created`。随后原样重复同一请求：
```sh
curl -i -X POST http://127.0.0.1:18080/api/sites \
  -H 'Content-Type: application/json' \
  --data '{"id":"site-conflict","name":"Conflict Site","latitude":35,"longitude":139,"instruments":["camera"]}'
```

## 实际错误输出
```text
HTTP/1.1 400 Bad Request
Content-Type: application/json
Date: Sat, 22 Aug 2026 13:46:45 GMT
Content-Length: 84

{"error":"register request: register site: duplicate site site-conflict: conflict"}
```

## 期望行为
重复站点 ID 的请求应返回 `409 Conflict`，使调用方能够停止重试；首次注册保持 `201 Created`，普通字段校验失败继续返回 `400 Bad Request`。
