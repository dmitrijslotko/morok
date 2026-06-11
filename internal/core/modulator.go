package core

// Modulator is a deterministic time profile m(t) ≥ 0. Modulators compose
// multiplicatively (non-negativity is closed under multiplication, so the
// product remains a valid intensity factor). Diurnal example:
// m(t) = 1 + Σ a_j·cos(2πjt/86400 + φ_j).
type Modulator interface {
	Factor(t Time) float64
	Bound(t Time, horizon float64) float64 // sup m on [t, t+horizon]
}
