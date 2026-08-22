# BUG_REPRO — skyroute__006

- 项目：`skyroute__006`
- 标准环境：Go 1.26.2；工作目录：`env/`
- 公开入口：service.App.RegisterSite / Capture / GetSite / Observations
- 期望行为：caller-owned instruments and tags must be isolated snapshots; expected later reads preserve original values

## 环境构建与编译

```bash
go version
go build ./...
go test ./...
```

基线环境构建、编译及公开回归测试已通过 Docker 验证。

## 故障触发步骤

### 1. first private test: returned site mutation changes later GetSite result

```bash
go test -count=1 -run TestStateIsolationAcrossSiteBoundary ./internal/service
```

退出码：`1`

实际输出：

```text
--- FAIL: TestStateIsolationAcrossSiteBoundary (0.00s)
    state_isolation_test.go:18: stored site changed through returned value: domain.Site{ID:"ridge", Name:"Ridge", Latitude:1, Longitude:2, Instruments:[]string{"tampered"}}
FAIL
FAIL	example.com/skyroute/internal/service	1.137s
FAIL
```

### 2. returned observation mutation changes later observation query

```bash
go test -count=1 -run TestStateIsolationAcrossObservationBoundary ./internal/service
```

退出码：`1`

实际输出：

```text
--- FAIL: TestStateIsolationAcrossObservationBoundary (0.00s)
    state_isolation_test.go:25: stored observation changed through returned value: []domain.Observation{domain.Observation{ID:"obs-1", SiteID:"ridge", Target:"M42", Signal:4, Tags:[]string{"tampered"}, CapturedAt:time.Date(1970, time.January, 1, 8, 0, 10, 0, time.Local)}}
FAIL
FAIL	example.com/skyroute/internal/service	1.628s
FAIL
```

### 3. normalization mutates caller-owned instruments slice

```bash
go test -count=1 -run TestNormalizationDoesNotMutateCaller ./internal/service
```

退出码：`1`

实际输出：

```text
--- FAIL: TestNormalizationDoesNotMutateCaller (0.00s)
    state_isolation_test.go:29: input instruments mutated: []string{"scope-a", "scope-a"}
FAIL
FAIL	example.com/skyroute/internal/service	0.854s
FAIL
```

## 结论

上述基线复现命令中，目标故障命令应失败（退出码非 0），其余回归命令保持通过；修复后目标命令应转为通过。
