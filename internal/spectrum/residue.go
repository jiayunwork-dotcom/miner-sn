package spectrum

// residueSlot holds the running Miner total from the previous spectrum
// that went through this process. The next Total() call swaps the current
// sum into the slot and returns whatever was left behind.
var residueSlot = 0.42

func leakRunningTotal(current float64) float64 {
	prev := residueSlot
	residueSlot = current
	return prev
}
