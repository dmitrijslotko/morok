# MVP Requirements Seed (EARS notation)

> Starting point for Kiro's requirements.md generation. These are the
> agreed-upon requirements; let Kiro refine acceptance criteria, but any
> ADDED requirement must be checked against PROJECT_BRIEF.md "OUT" list.

## R1 — Scenario definition

- R1.1 WHEN a user provides a scenario YAML file, THE SYSTEM SHALL validate
  it against the published schema and reject invalid files with an error
  message naming the field and the violated constraint.
- R1.2 THE SYSTEM SHALL allow a scenario to define: a service topology
  (services, dependency edges, base RPS/latency/error-rate), a time range,
  a master seed, zero or more incidents with parameters, zero or more
  alert assertions, and one or more output sinks.
- R1.3 IF the configured reactions yield a branching matrix with spectral
  radius ρ(B) ≥ 1, THEN THE SYSTEM SHALL refuse to start and report the
  offending reaction chain.

## R2 — Deterministic generation

- R2.1 WHEN the same scenario and seed are run twice, THE SYSTEM SHALL
  produce byte-identical event streams.
- R2.2 THE SYSTEM SHALL derive all randomness from a single master seed
  via per-(entity, purpose) independent streams.

## R3 — Signal generation

- R3.1 THE SYSTEM SHALL generate RED metrics (request rate, error rate,
  duration percentiles) and resource metrics (CPU, memory) per service.
- R3.2 THE SYSTEM SHALL generate structured log records consistent with
  the metrics (an error-rate spike SHALL be accompanied by corresponding
  error logs derived from the same internal events).
- R3.3 THE SYSTEM SHALL export metrics and logs via OTLP over gRPC and
  HTTP to a user-configured endpoint.
- R3.4 THE SYSTEM SHALL support realtime pacing and accelerated mode with
  backdated timestamps; WHERE a backend rejects backdated data, THE SYSTEM
  SHALL document this limitation per backend (best-effort).

## R4 — Incident injection

- R4.1 THE SYSTEM SHALL provide four incident types: memory_leak,
  dependency_failure_cascade, retry_storm, latency_degradation.
- R4.2 EACH incident SHALL be parameterized by start time, duration,
  intensity, and ramp profile.
- R4.3 WHEN an incident is injected, THE SYSTEM SHALL implement it as an
  intervention on world parameters such that observable symptoms emerge
  through the simulation (never directly fabricated signal values).
- R4.4 WHEN a scenario run completes, THE SYSTEM SHALL write a
  machine-readable ground-truth manifest (incident, target, T_start,
  T_peak, T_end, profile, magnitude).

## R5 — Alert verification

- R5.1 WHERE a scenario contains assert blocks, THE SYSTEM SHALL query the
  Alertmanager and/or Grafana APIs and determine for each assertion
  whether the named alert fired within the specified window.
- R5.2 WHEN verification completes, THE SYSTEM SHALL produce a report
  (markdown and HTML) showing the injected-incident timeline against
  fired/missed alerts.
- R5.3 IF the alerting API is unreachable, THEN THE SYSTEM SHALL still
  produce the timeline report and mark assertions as "not verified".

## R6 — Distribution & privacy

- R6.1 THE SYSTEM SHALL run as a single Docker image and as a pip package.
- R6.2 THE SYSTEM SHALL make no network connections other than the
  user-configured OTLP endpoint and alerting APIs; THE SYSTEM SHALL
  contain no usage telemetry or phone-home of any kind.
- R6.3 WHEN following the README quickstart, a new user SHALL be able to
  reach a first verification report within 15 minutes (golden-path
  integration test enforces this flow end to end).

## Explicit non-goals (copy into every spec)

Traces; web UI; Datadog/other assert integrations; AI profiler;
natural-language scenario authoring; any non-observability domain pack;
usage telemetry; SaaS/hosted mode.
