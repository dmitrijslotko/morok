package core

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
