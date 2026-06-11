package core

import "math/rand/v2"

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
