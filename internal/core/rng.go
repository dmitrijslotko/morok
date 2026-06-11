package core

import "math/rand/v2"

// RNGHierarchy derives independent reproducible streams from one master
// seed: PRF(seed, keyParts...) -> *rand.Rand. Implementation MUST use a
// stable key derivation (blake2b over the joined key), never Go's map
// iteration order or runtime hash. Same seed + same key = same stream
// across runs, OS, and architectures.
type RNGHierarchy interface {
	Stream(keyParts ...string) *rand.Rand
}
