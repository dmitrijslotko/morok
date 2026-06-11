package core

import "math/rand/v2"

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
