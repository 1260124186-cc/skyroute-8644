# BUG_REPRO — skyroute__014

- 公开入口：`POST /api/windows`
- 期望：首次创建同一窗口 ID 返回 201；重复 ID 返回 409；字段校验错误返回 400。

## 复现

```bash
go test -count=1 -run TestDuplicateWindowReturnsConflict ./internal/transport
go test -count=1 -run TestInvalidWindowStillReturnsBadRequest ./internal/transport
```

基线中第一条测试失败：重复窗口返回 400，错误链包含 `add window: add window: save window: conflict`；第二条测试通过。修复后两条均应通过。
