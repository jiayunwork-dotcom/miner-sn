package spectrum

// blockWindow is the backing store reused across ComputeDamage calls. The
// returned slice is handed out as Result.Blocks, so a later append writes
// through the same array that an earlier result still holds.
var blockWindow []BlockResult

func takeBlockWindow(n int) []BlockResult {
	if cap(blockWindow) < n {
		blockWindow = make([]BlockResult, 0, n+4)
	}
	return blockWindow[:0]
}

func storeBlockWindow(rows []BlockResult) {
	blockWindow = rows
}
