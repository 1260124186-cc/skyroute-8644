# BUG_REPRO — skyroute__011

- 项目：`skyroute__011`
- 标准环境：Go 1.26.2；工作目录：`env/`
- 公开入口：POST /api/observations
- 期望行为：negative signal must be 422; other malformed observation input remains 400; known observation creation remains 201

## 环境构建与编译

```bash
go version
go build ./...
go test ./...
```

基线环境构建、编译及公开回归测试已通过本地验证，Docker 验证将在交付前执行。

## 故障触发步骤

### 1. negative signal is misclassified as ordinary bad request

```bash
go test -count=1 -run TestInvalidObservationSignalStatus ./internal/transport
```

退出码：`1`

实际输出：

```text
--- FAIL: TestInvalidObservationSignalStatus (0.00s)
    invalid_observation_test.go:26: status=400 body={"error":"capture observation: capture validation: invalid observation: signal must be non-negative"}
FAIL
FAIL	example.com/skyroute/internal/transport	2.052s
FAIL
```

### 2. known observation creation remains a regression check

```bash
go test -count=1 -run TestKnownObservationStillCreated ./internal/transport
```

退出码：`0`

实际输出：

```text
ok  	example.com/skyroute/internal/transport	0.789s
```

## 结论

上述基线复现命令中，目标故障命令应失败（退出码非 0），回归命令保持通过；诊断修复建议应为在 HTTP 边界使用 `errors.Is(err, domain.ErrInvalidObservation)` 识别经过 catalog 与 service 包装的 typed error，而不是直接相等比较。
