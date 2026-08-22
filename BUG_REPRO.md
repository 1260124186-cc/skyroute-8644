# Bug reproduction

## Symptom

已取消的窗口创建仍返回 201。

## Public entry point

`POST /api/windows`

## Reproduction

取消请求后仍保存窗口。

## Root cause

transport、service、planner 与 storage 以 context.WithoutCancel 剥离请求取消。

## Verification

```sh
# Covers POST /api/windows
go test -count=1 -run TestCancelledWindowCreateDoesNotPersist ./internal/transport
go test -count=1 -run TestActiveWindowCreateStillPersists ./internal/transport
```
