# PROJECT BRIEF — morok: incident rehearsal engine

> Feed this brief to Kiro when creating the first spec. It is the single
> source of truth for WHAT we are building and WHY. Steering files in
> `.kiro/steering/` cover HOW (tech, structure, conventions).

## One-sentence pitch

A CLI tool that generates a statistically plausible stream of telemetry
(metrics + logs over OTLP) for a user-described service topology, injects a
labeled incident of a chosen type, and reports whether the user's alerts
caught it — monitoring testing ("fire drill for your alerting"), before the
incident happens in production.

## Product category

NOT a "synthetic data generator" (that positioning drifts toward Faker/flog
and funded synthetic-data platforms). The category is **monitoring testing /
incident rehearsal** — think "k6 for observability": the event engine inside
is an implementation detail, the product is the verdict "your alerts caught
it / slept through it".

## Target user (MVP)

SRE / platform engineer who:

- owns Prometheus/Grafana/Alertmanager (or OTLP-compatible) monitoring,
- has alert rules that have never been verified against a real incident,
- learns that an alert is broken only when a production incident exposes it.

## Definition of Done for MVP (the 15-minute test)

A stranger SRE can, within 15 minutes: `docker run`, point the tool at their
OTLP endpoint, run the `memory_leak` scenario, and receive a report showing
whether their alerts fired within the asserted window. Everything not
serving these 15 minutes is out of MVP scope.

## MVP scope (agreed)

IN:

1. Core event engine: discrete-event simulation, heap-based loop, seeded
   deterministic RNG hierarchy (same seed = byte-identical run).
2. World model: small service topology in YAML (services, dependencies,
   base RPS / latency / error rate). Hand-written, no autodiscovery.
3. Signals: metrics (RED + CPU/memory) and structured logs, both projected
   from the SAME internal events (cross-signal consistency by construction).
   Traces are explicitly v1.1, not MVP.
4. Incident library, exactly 4: memory_leak, dependency_failure_cascade,
   retry_storm, latency_degradation. Each parameterized (start, duration,
   intensity, ramp profile) and emitting a machine-readable ground-truth
   manifest.
5. Output: OTLP (gRPC + HTTP) only. Two modes: realtime; accelerated with
   backdated timestamps (best-effort, backend quirks documented).
6. Verification: scenario YAML contains assert blocks ("alert N must fire
   within M minutes of T1"); checked via Alertmanager + Grafana APIs only.
   Report: markdown/HTML timeline of injected vs caught.
7. Packaging: CLI + YAML scenarios, single Docker image, example scenarios,
   README with the 15-minute path.

OUT (explicitly, to resist scope creep):

- Client-side AI profiler ("learn the shape of my real telemetry") — v2.
- Natural-language scenario authoring (AI interface) — later.
- Traces; web UI; Datadog assert integration; fraud/banking/CDR domain
  packs (the "DLC" model comes after the first vertical proves out).
- ANY usage telemetry. Principle #1: the tool is mute. Zero outbound
  connections except the user-configured OTLP endpoint and the user's
  alerting APIs. This is a product promise, not a default.

## Architecture (agreed, see reference/core_protocols_spec.py)

Mathematical basis: marked temporal point processes with conditional
intensity λ\*(t,k|H_t,θ(t)). Five primitives, each a Protocol:

- World: typed entity graph + live parameter vector θ(t); journaled writes.
- Process: spontaneous events (Poisson, Hawkes with α<1, semi-Markov FSM,
  schedules). intensity() is ground truth; next_event() may shortcut.
- Modulator: multiplicative time profiles m(t) (diurnal Fourier, trend).
- Reaction: caused events = multivariate Hawkes / branching process.
  Static validation: spectral radius ρ(B) < 1 of offspring matrix, refuse
  to start otherwise. Runtime guard: max causal depth per event.
- Intervention: do(θ_i := f(t)) on [T1,T2]; self-labeling into ground truth.
  Anomalies are interventions on world parameters; consequences EMERGE via
  reactions (causal honesty by construction — never hand-drawn curves).
- Emitter: randomness-free measurable projection event -> records;
  windowed functionals for metrics. No rng parameter BY DESIGN.

Engine core never imports domain words. Domain pack = entity schemas +
process presets + reaction library + intervention library + emitters,
registered via entry points (pytest-plugin style).

## Tech & licensing decisions (agreed)

- Go 1.23+ (decision changed from Python 2026-06-11: distribution as a single
  static binary and cultural fit with the SRE/observability ecosystem outweigh
  Python's math-library convenience). gonum for statistics; reproducible
  RNG streams via blake2b-keyed math/rand/v2. See steering/tech.md.
- Open core, Apache 2.0 for the engine + 4 base incidents + OTLP + CLI.
  Future paid layer (separate private repo, clean API boundary from day 1):
  advanced incident packs, client-side profiler, team features, CI runs.
  Keep a FREE_FOREVER.md in the repo from the first commit.
- Name: morok. Reserve same evening: github org, morok.dev domain, Docker Hub, PyPI placeholder (anti-confusion even for a Go project), crates.io optional. Check TMview for trademark conflicts before committing.

## Validation discipline (agreed — the project's biggest risk is skipping this)

- 5 conversations with SREs DURING phase 1, not after phase 3; minimum 2
  outside the author's employer. Question: "When did you last discover an
  alert was broken — from an incident? How do you verify alerts today?"
- Employer (1NCE) is a great pilot but counts as ZERO toward market
  validation (friendly-first-customer bias). Order: read employment
  contract IP clauses -> framed conversation with manager ("pilot
  opportunity for the company") -> external conversations in parallel.
- First repo artifact BEFORE the engine loop: the basis test — express 3
  scenarios from 3 domains (memory_leak telemetry / fraud burst / CDR
  roaming storm) in scenario YAML on paper. If any requires contortions,
  the primitive basis has a hole — find it on paper, not in month 2.

## Build phases (agreed estimate: 6–8 weekends total)

- Phase 1 (3–4 weekends): core + world + metrics + memory_leak + OTLP +
  CLI. Vertical slice demoable on own Grafana. SRE conversations start here.
- Phase 2 (2–3 weekends): logs, remaining 3 incidents, ground-truth
  manifest, Alertmanager/Grafana asserts, report.
- Phase 3: polish the 15-minute path, README, examples; pilots (1NCE +
  2 external SREs).
