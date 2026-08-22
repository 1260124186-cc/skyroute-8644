# 修复前故障复现（Docker）

## 项目与标准命令
SkyRoute 是一个 Go HTTP 服务，默认监听 `:18080`。本次在 Docker 当前平台 `linux/arm64` 复现。

构建镜像：
```sh
docker build -f benzhi.Dockerfile -t skyroute-bug-022 .
```

启动服务：
```sh
docker run --rm -p 18080:18080 -e SKYROUTE_ADDR=:18080 skyroute-bug-022 go run ./cmd/skyroute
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
在服务运行期间，向窗口接口提交一个格式正确、但 `site_id` 不存在的请求：
```sh
curl -i -X POST http://127.0.0.1:18080/api/windows \
  -H 'Content-Type: application/json' \
  --data '{"id":"window-missing-site","site_id":"missing-site","instrument":"camera","target":"Andromeda","start":"2026-08-22T00:00:00Z","end":"2026-08-22T01:00:00Z","priority":1}'
```

## 实际错误输出
```text
HTTP/1.1 400 Bad Request
Content-Type: application/json
Date: Sat, 22 Aug 2026 13:46:45 GMT
Content-Length: 83

{"error":"add window: validate window site: site missing-site missing: not found"}
```

## 期望行为
引用不存在站点的窗口请求应返回 `404 Not Found`，以便调用方把缺失资源与窗口字段校验失败的 `400 Bad Request` 区分开；引用已存在站点且字段合法的窗口请求应继续返回 `201 Created`。
