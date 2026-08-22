# Bug reproduction

## Symptom

已取消的观测创建仍返回 201。

## Public entry point

`POST /api/observations`

## Reproduction

取消请求后仍保存观测。

## Root cause

transport、service、catalog 与 storage 以 context.WithoutCancel 剥离请求取消。

## Verification

```sh
# Covers POST /api/observations
go test -count=1 -run TestCancelledObservationCreateDoesNotReturnCreated ./internal/transport
go test -count=1 -run TestActiveObservationCreateStillReturnsCreated ./internal/transport
```
