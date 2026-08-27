# Skyroute Observation Window Service

Skyroute helps a small astronomy team register observing sites and observations, then plan non-overlapping observation windows for an instrument. It is a local, deterministic Go HTTP service backed by in-memory storage.

## Run

```bash
go run ./cmd/skyroute
```

The service listens on `:18080`. Health is available at `GET /healthz`.

## Main workflows

- Register an observation site and inspect its metadata.
- Capture observations with tags and query them by site or tag.
- Submit candidate windows and plan a conflict-free schedule.
- Produce an operational summary for the selected night.

## Test

```bash
go build ./...
go test ./...
```

## Configuration

`SKYROUTE_ADDR` optionally changes the listen address.
