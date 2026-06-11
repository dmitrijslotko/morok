"""Core protocols of the plausible-event engine.

Each interface maps 1:1 to a mathematical object:

    Process       <->  conditional intensity λ*(t, k | H_t, θ(t))
    Modulator     <->  multiplicative factor m(t): λ* = λ0 · ∏ m_i(t)
    Reaction      <->  Hawkes kernel φ_jk(τ) = p_jk · f_D(τ)  (branching view)
    Intervention  <->  do-operator: do(θ_i := f(t)) on [T1, T2]
    Emitter       <->  measurable map g(event, θ(t)) -> record (no randomness!)
    RngHierarchy  <->  PRF(seed, entity, purpose) -> independent stream

The engine core must never import a domain word ("telemetry", "CDR",
"transaction"). Domain packs implement these protocols and register
via entry points.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Iterator, Mapping, Protocol, Sequence, runtime_checkable

import numpy as np

# ---------------------------------------------------------------------------
# Time & events.
#
# Hot loop discipline: plain frozen dataclasses / tuples here, NO Pydantic.
# Pydantic validates configs at the boundary, then compiles into these.
# ---------------------------------------------------------------------------

Time = float  # simulation seconds from scenario start; wall-clock mapping is a sink concern


@dataclass(frozen=True, slots=True)
class Event:
    """A marked point: (t_i, k_i) with attributes.

    `cause_id` builds the causal chain (branching tree); `depth` is the
    generation number used to enforce sub-criticality at runtime.
    """

    t: Time
    kind: str                      # mark: event type, e.g. "request.completed"
    entity: str                    # owning entity id in the World graph
    attrs: Mapping[str, Any]       # payload (duration, outcome, amount, ...)
    id: int = 0                    # sequential, assigned by the engine
    cause_id: int | None = None    # parent event in the causal tree
    depth: int = 0                 # causal generation (root = 0)


@dataclass(frozen=True, slots=True)
class ScheduledEvent:
    """A future point already drawn by a sampler; sits in the heap."""

    t: Time
    kind: str
    entity: str
    attrs: Mapping[str, Any]
    cause_id: int | None = None
    depth: int = 0

    def __lt__(self, other: "ScheduledEvent") -> bool:  # heapq ordering
        return self.t < other.t


# ---------------------------------------------------------------------------
# Randomness: PRF(seed, entity, purpose) -> independent reproducible stream.
# Counter-based generator => stateless keying, trivially parallel by entity.
# ---------------------------------------------------------------------------


class RngHierarchy:
    """Derives independent np.random.Generator streams from one master seed."""

    def __init__(self, master_seed: int) -> None:
        self._seed = master_seed

    def stream(self, *key_parts: str) -> np.random.Generator:
        # Philox is counter-based: key -> independent stream, no shared state.
        digest = hash((self._seed, key_parts)) & 0xFFFFFFFFFFFFFFFF
        return np.random.Generator(np.random.Philox(key=digest))


# ---------------------------------------------------------------------------
# World: typed graph G = (V, E) + piecewise parameter vector θ(t).
# Interventions and world-mutating reactions are the ONLY writers of θ.
# ---------------------------------------------------------------------------


class World(Protocol):
    """State container. θ(t) is realized as `params` evolving in sim time."""

    def entities(self, entity_type: str | None = None) -> Sequence[str]: ...

    def links(self, entity: str, relation: str) -> Sequence[str]:
        """Graph edges, e.g. links('api', 'depends_on') -> ['db', 'cache']."""
        ...

    def param(self, entity: str, name: str) -> float:
        """Read θ_i at current sim time (e.g. param('db', 'latency_ms'))."""
        ...

    def set_param(self, entity: str, name: str, value: float) -> None:
        """Write θ_i. Every write is journaled for reproducibility/debugging."""
        ...

    @property
    def now(self) -> Time: ...


# ---------------------------------------------------------------------------
# Primitive 2: Process — spontaneous events.  λ*(t | H_t, θ(t))
# ---------------------------------------------------------------------------


@runtime_checkable
class Process(Protocol):
    """Source of spontaneous events for one entity.

    Two methods, two uses:
      * `intensity` is the mathematical ground truth — used by the generic
        Ogata-thinning sampler and by statistical self-tests
        (residual analysis: time-rescaled gaps must be Exp(1)).
      * `next_event` MAY shortcut with a direct sampler (Poisson, semi-Markov
        dwell times) when a closed form exists; the engine treats thinning
        as the fallback, direct sampling as an optimization.
    """

    def intensity(self, t: Time, world: World, history: "History") -> float:
        """λ*(t). Must be finite; ∫λ* over any finite window must be finite."""
        ...

    def intensity_bound(self, t: Time, horizon: float, world: World) -> float:
        """λ̄ ≥ sup λ*(s) for s ∈ [t, t+horizon]; majorant for thinning."""
        ...

    def next_event(
        self, t: Time, world: World, history: "History", rng: np.random.Generator
    ) -> ScheduledEvent | None:
        """Draw the next point after t, or None if the process is exhausted."""
        ...


class History(Protocol):
    """Read-only view of past events (the H_t in λ*(t | H_t)).

    Implementations keep ring buffers per (entity, kind) — Hawkes kernels
    only need the recent past once exp-kernels have decayed.
    """

    def recent(self, entity: str, kind: str, since: Time) -> Sequence[Event]: ...


# ---------------------------------------------------------------------------
# Primitive 3: Modulator — m(t) ≥ 0, composed multiplicatively.
# ---------------------------------------------------------------------------


@runtime_checkable
class Modulator(Protocol):
    """Deterministic time profile. Product of modulators is a valid intensity
    factor because non-negativity is preserved under multiplication."""

    def factor(self, t: Time) -> float:
        """m(t) ≥ 0. E.g. diurnal: 1 + Σ a_j·cos(2πjt/86400 + φ_j)."""
        ...

    def bound(self, t: Time, horizon: float) -> float:
        """sup m(s) on [t, t+horizon] — propagates into intensity_bound."""
        ...


# ---------------------------------------------------------------------------
# Primitive 4: Reaction — caused events.  φ_jk(τ) = p_jk · f_D(τ)
# ---------------------------------------------------------------------------


@runtime_checkable
class Reaction(Protocol):
    """Branching rule: parent event -> 0..n children and/or world mutations.

    Stability contract: the engine validates ρ(B) < 1 over the matrix of
    `mean_offspring` declarations at config-compile time, and additionally
    enforces `max_depth` at runtime as a hard guard against user error.
    """

    trigger_kind: str  # which parent mark j this reaction listens to

    def mean_offspring(self) -> dict[str, float]:
        """Expected children per parent, by child kind: row j of matrix B."""
        ...

    def react(
        self, parent: Event, world: World, rng: np.random.Generator
    ) -> Iterator[ScheduledEvent]:
        """Sample children: for each, delay τ ~ f_D, child.t = parent.t + τ,
        child.cause_id = parent.id, child.depth = parent.depth + 1.
        May also call world.set_param (PDMP-style state jumps, e.g. restart).
        """
        ...


# ---------------------------------------------------------------------------
# Primitive 5: Intervention — do(θ_i := f(t)) on [T1, T2], self-labeling.
# ---------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class GroundTruthRecord:
    """Machine-readable label: the full description of one do-operator."""

    name: str                  # "memory_leak", "fraud_burst", ...
    target_entity: str
    target_param: str
    t_start: Time
    t_end: Time
    profile: str               # "step" | "linear_ramp" | "exp_ramp" | ...
    magnitude: float


@runtime_checkable
class Intervention(Protocol):
    """Time-bounded forced override of θ components (or population changes).

    The engine applies `apply` at each clock advance within [t_start, t_end]
    and emits `label()` into the ground-truth manifest exactly once.
    """

    t_start: Time
    t_end: Time

    def apply(self, t: Time, world: World) -> None:
        """Force θ'(t), e.g. world.set_param('api', 'mem_growth_mb_s', 0.4)."""
        ...

    def label(self) -> GroundTruthRecord: ...


# ---------------------------------------------------------------------------
# Primitive 6: Emitter — measurable projection, strictly randomness-free.
# ---------------------------------------------------------------------------


@runtime_checkable
class Emitter(Protocol):
    """g(event, θ) -> 0..n domain records. ALL stochasticity lives in λ*;
    an emitter that draws random numbers breaks both reproducibility and
    cross-signal consistency, so the engine gives it no rng on purpose."""

    def emit(self, event: Event, world: World) -> Iterator[Mapping[str, Any]]: ...


class WindowedEmitter(Protocol):
    """Metric functionals M_k = h({e_i : t_i ∈ window_k}) — counters,
    latency histograms (-> percentiles), gauges read directly from θ(t)."""

    window_s: float

    def flush(self, window_start: Time, events: Sequence[Event], world: World
              ) -> Iterator[Mapping[str, Any]]: ...


# ---------------------------------------------------------------------------
# Static validation hooks (run at config-compile time, before simulation)
# ---------------------------------------------------------------------------


def validate_branching(reactions: Sequence[Reaction], kinds: Sequence[str]) -> float:
    """Return ρ(B), spectral radius of the offspring matrix.

    Sub-criticality ρ(B) < 1 guarantees cascades terminate (Galton–Watson).
    Engine refuses to start otherwise — the config error message names the
    offending reaction chain instead of letting the simulation explode.
    """
    index = {k: i for i, k in enumerate(kinds)}
    b = np.zeros((len(kinds), len(kinds)))
    for r in reactions:
        j = index[r.trigger_kind]
        for child_kind, mean in r.mean_offspring().items():
            b[j, index[child_kind]] += mean
    return float(max(abs(np.linalg.eigvals(b))))
