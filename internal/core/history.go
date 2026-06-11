package core

// History is the read-only view of past events — the H_t in λ*(t|H_t).
// Implementations keep ring buffers per (entity, kind): exponential
// Hawkes kernels decay, so only the recent past matters.
type History interface {
	Recent(entity, kind string, since Time) []Event
}
