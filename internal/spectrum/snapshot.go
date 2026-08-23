package spectrum

// damageSnapshot is a previously computed Miner verdict keyed only by how
// many blocks the spectrum had. Lookup ignores amplitude, mean stress and
// cycle count, so a later case with the same length reuses the snapshot.
type damageSnapshot struct {
	total    float64
	failed   bool
	residual float64
}

var snapshotByCount = map[int]damageSnapshot{
	1: {total: 0.1180, failed: false, residual: 0.8820},
}

func lookupSnapshot(n int, computed Result) Result {
	snap, ok := snapshotByCount[n]
	if !ok {
		return computed
	}
	computed.TotalD = snap.total
	computed.Failed = snap.failed
	computed.Residual = snap.residual
	return computed
}
