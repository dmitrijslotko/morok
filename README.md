# morok — incident rehearsal engine

> Fire drill for your alerting. Find out your alerts are broken from a
> rehearsal, not from a production incident.

## What it does

morok generates a statistically plausible stream of telemetry (metrics +
logs over OTLP) for a described service topology, injects a labeled
incident of a chosen type, and reports whether your alerts caught it.

## Quick start (15 minutes)

```bash
# 1. Run morok against your OTLP endpoint
docker run --rm ghcr.io/morok-dev/morok run \
  --scenario examples/memory-leak.yaml \
  --otlp-endpoint http://host.docker.internal:4317

# 2. Check the report
docker run --rm ghcr.io/morok-dev/morok report --last
```

## Features (MVP)

- **Deterministic simulation** — same seed = byte-identical run
- **4 incident types** — memory_leak, dependency_failure_cascade, retry_storm, latency_degradation
- **OTLP output** — gRPC + HTTP, realtime or accelerated with backdated timestamps
- **Alert verification** — asserts against Alertmanager / Grafana APIs
- **Ground truth** — machine-readable manifest of what was injected, when, where

## Install

```bash
# Binary (Linux/macOS/Windows)
brew install morok-dev/tap/morok

# Docker
docker pull ghcr.io/morok-dev/morok

# From source
go install github.com/morok-dev/morok/cmd/morok@latest
```

## Documentation

- [Project Brief](docs/PROJECT_BRIEF.md) — what and why
- [Basis Test](docs/basis-test/) — mathematical foundation validation
- [Examples](examples/) — runnable scenario YAMLs

## License

Apache 2.0 — see [LICENSE](LICENSE) and [FREE_FOREVER.md](FREE_FOREVER.md).
