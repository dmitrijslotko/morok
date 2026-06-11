package core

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
