package core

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
