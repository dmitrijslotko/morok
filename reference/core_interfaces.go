// Package core defines the five primitive interfaces of the morok engine.
//
// Each interface maps 1:1 to a mathematical object (see
// reference/core_protocols_spec.py for the full derivation):
//
//	Process       <->  conditional intensity λ*(t, k | H_t, θ(t))
//	Modulator     <->  multiplicative factor m(t): λ* = λ0 · ∏ m_i(t)
//	Reaction      <->  Hawkes kernel φ_jk(τ) = p_jk · f_D(τ)  (branching view)
//	Intervention  <->  do-operator: do(θ_i := f(t)) on [T1, T2]
//	Emitter       <->  measurable map g(event, θ(t)) -> record (no randomness!)
//	RNGHierarchy  <->  PRF(seed, entity, purpose) -> independent stream
//
// The engine core must never import a domain word ("telemetry", "CDR").
// Domain packs implement these interfaces and register via the pack registry.
package core

import "math/rand/v2"

// Time is simulation seconds from scenario start. Wall-clock mapping
// (realtime pacing, accelerated backdating) is a sink concern.
type Time = float64

// Event is a realized marked point (t_i, k_i) with attributes.
// CauseID/Depth materialize the causal (branching) tree: ground truth
// reports can explain every symptom as a chain back to an intervention.
type Event struct {
	T      Time
	Kind   string         // mark: event type, e.g. "request.completed"
	Entity string         // owning entity id in the World graph
	Attrs  map[string]any // payload (duration, outcome, amount, ...)
	ID     uint64         // sequential, assigned by the engine
	Cause  uint64         // parent event id; 0 = spontaneous root
	Depth  uint16         // causal generation; runtime guard vs. cascades
}

// ScheduledEvent is a future point already drawn by a sampler (heap item).
type ScheduledEvent struct {
	T      Time
	Kind   string
	Entity string
	Attrs  map[string]any
	Cause  uint64
	Depth  uint16
}

// RNGHierarchy derives independent reproducible streams from one master
// seed: PRF(seed, keyParts...) -> *rand.Rand. Implementation MUST use a
// stable key derivation (blake2b over the joined key), never Go's map
// iteration order or runtime hash. Same seed + same key = same stream
// across runs, OS, and architectures.
type RNGHierarchy interface {
	Stream(keyParts ...string) *rand.Rand
}

// World is the typed entity graph G=(V,E) plus the live parameter
// vector θ(t). Interventions and world-mutating reactions are the ONLY
// writers; every SetParam call is journaled (sim time, writer, old, new).
type World interface {
	Entities(entityType string) []string
	Links(entity, relation string) []string // e.g. Links("api","depends_on")
	Param(entity, name string) float64      // read θ_i at current sim time
	SetParam(entity, name string, v float64)
	Now() Time
}

// History is the read-only view of past events — the H_t in λ*(t|H_t).
// Implementations keep ring buffers per (entity, kind): exponential
// Hawkes kernels decay, so only the recent past matters.
type History interface {
	Recent(entity, kind string, since Time) []Event
}

// Process is a source of spontaneous events for one entity.
//
// Intensity is the mathematical ground truth — used by the generic
// Ogata-thinning sampler and by statistical self-tests (time-rescaling
// residuals must be Exp(1)). NextEvent MAY shortcut with a direct
// sampler (Poisson, semi-Markov dwell times) when a closed form exists;
// the engine treats thinning as fallback, direct sampling as optimization.
type Process interface {
	// Intensity returns λ*(t). Must be finite and non-negative.
	Intensity(t Time, w World, h History) float64
	// IntensityBound returns λ̄ ≥ sup λ*(s), s ∈ [t, t+horizon] — the
	// majorant for thinning. Propagates Modulator.Bound.
	IntensityBound(t Time, horizon float64, w World) float64
	// NextEvent draws the next point after t, or nil if exhausted.
	NextEvent(t Time, w World, h History, rng *rand.Rand) *ScheduledEvent
}

// Modulator is a deterministic time profile m(t) ≥ 0. Modulators compose
// multiplicatively (non-negativity is closed under multiplication, so the
// product remains a valid intensity factor). Diurnal example:
// m(t) = 1 + Σ a_j·cos(2πjt/86400 + φ_j).
type Modulator interface {
	Factor(t Time) float64
	Bound(t Time, horizon float64) float64 // sup m on [t, t+horizon]
}

// Reaction is a branching rule: parent event -> 0..n children and/or
// world mutations (PDMP-style jumps, e.g. restart on memory threshold).
//
// Stability contract: scenario compile builds the offspring matrix B from
// MeanOffspring declarations and refuses ρ(B) ≥ 1 (sub-critical
// Galton–Watson guarantees cascades terminate), naming the offending
// chain. Runtime additionally enforces a max Depth as a hard guard.
type Reaction interface {
	// TriggerKind is the parent mark j this reaction listens to.
	TriggerKind() string
	// MeanOffspring is row j of matrix B: expected children per parent,
	// keyed by child kind. Honest declarations are a correctness duty.
	MeanOffspring() map[string]float64
	// React samples children: delay τ ~ f_D, child.T = parent.T + τ,
	// child.Cause = parent.ID, child.Depth = parent.Depth + 1.
	React(parent Event, w World, rng *rand.Rand) []ScheduledEvent
}

// GroundTruthRecord is the machine-readable label of one do-operator —
// the full description an assert/report consumes.
type GroundTruthRecord struct {
	Name         string // "memory_leak", ...
	TargetEntity string
	TargetParam  string
	TStart, TEnd Time
	Profile      string // "step" | "linear_ramp" | "exp_ramp"
	Magnitude    float64
}

// Intervention is a time-bounded forced override of θ components (or a
// population change). The engine calls Apply at each clock advance within
// [TStart, TEnd] and writes Label() into the ground-truth manifest once.
// Anomalies are interventions; their symptoms must EMERGE via reactions —
// never fabricate signal values directly (causal honesty by construction).
type Intervention interface {
	Window() (start, end Time)
	Apply(t Time, w World)
	Label() GroundTruthRecord
}

// Emitter is a measurable projection g(event, θ) -> 0..n domain records.
// It receives NO rng by design: all stochasticity lives in λ*; an emitter
// drawing random numbers would break reproducibility AND cross-signal
// consistency (metrics and logs must tell one story from one event).
type Emitter interface {
	Emit(e Event, w World) []map[string]any
}

// WindowedEmitter computes metric functionals M_k = h({e_i : t_i ∈ W_k})
// — counters, latency histograms (-> percentiles), gauges read from θ(t).
type WindowedEmitter interface {
	WindowSeconds() float64
	Flush(windowStart Time, events []Event, w World) []map[string]any
}
