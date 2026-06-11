# Free Forever

The following components of morok are free and open-source (Apache 2.0)
and will remain so permanently:

- The core event engine (discrete-event simulation, RNG hierarchy)
- The 4 base incident types: memory_leak, dependency_failure_cascade,
  retry_storm, latency_degradation
- OTLP output (gRPC + HTTP)
- CLI (`morok run`, `morok validate`, `morok report`)
- Scenario YAML schema and validation
- Alert verification against Alertmanager and Grafana APIs

## Paid layer (separate private repository, future)

- Advanced incident packs (additional domains and scenarios)
- Client-side AI profiler ("learn the shape of my real telemetry")
- Team/CI features (shared scenario libraries, scheduled runs, dashboards)

The boundary is clear: "an individual engineer testing their own alerts" = free;
"a team/company process" = paid.
