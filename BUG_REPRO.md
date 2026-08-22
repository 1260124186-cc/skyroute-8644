# 修复前故障复现（Docker）

## 项目与标准命令

SkyRoute 是一个天文观测服务。当前平台使用 Docker 构建 bug 环境，并在容器外以 Go 的定向测试命令触发可观察故障。

## 环境构建与编译

```bash
docker build -f benzhi.Dockerfile -t go-skyroute__020-bug:20260822 .
docker run --rm go-skyroute__020-bug:20260822 go build ./...
```

本机 arm64 平台镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤

```bash
go test -count=1 -run TestCancelledSitesListDoesNotReturnSnapshot ./internal/transport
```

## 实际错误输出

```text
cancelled sites list returned
```

## 期望行为

取消后的 GET /api/sites 仍返回完整站点列表 不应发生；正常业务请求仍应保持原有成功行为。
