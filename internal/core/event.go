package core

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
