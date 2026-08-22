# BUG_REPRO — skyroute__016

- 公开入口：`POST /api/windows/plan`
- 期望：已取消请求不能生成计划；未取消请求仍可从已保存窗口生成计划。

## 复现

```bash
go test -count=1 -run TestCancelledPlanRequestDoesNotReturnSchedule ./internal/transport
go test -count=1 -run TestActiveStoredWindowPlanSucceeds ./internal/transport
```

基线中第一条测试失败：已取消请求仍返回 200 和计划窗口；第二条测试通过。修复后两条均应通过。
