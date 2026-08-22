# BUG_REPRO — skyroute__007

- 项目：`skyroute__007`
- 标准环境：Go 1.26.2；工作目录：`env/`
- 公开入口：POST /api/observations
- 期望行为：unknown site must be 404; known site creation must remain 201

## 环境构建与编译

```bash
go version
go build ./...
go test ./...
```

基线环境构建、编译及公开回归测试已通过 Docker 验证。

## 故障触发步骤

### 1. unknown observation site returns wrong HTTP status

```bash
go test -count=1 -run TestUnknownObservationSiteStatus ./internal/transport
```

退出码：`1`

实际输出：

```text
--- FAIL: TestUnknownObservationSiteStatus (0.00s)
    unknown_observation_test.go:13: status=400 body={"error":"capture observation: observation site: site lookup: not found"}
FAIL
FAIL	example.com/skyroute/internal/transport	1.187s
FAIL
```

### 2. known-site observation creation remains regression check

```bash
go test -count=1 -run TestKnownObservationStillCreated ./internal/transport
```

退出码：`0`

实际输出：

```text
ok  	example.com/skyroute/internal/transport	0.790s
```

## 结论

上述基线复现命令中，目标故障命令应失败（退出码非 0），其余回归命令保持通过；修复后目标命令应转为通过。
