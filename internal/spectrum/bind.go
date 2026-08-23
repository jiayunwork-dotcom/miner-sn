package spectrum

import "fmt"

// pendingBind is leftover from a previous spectrum whose bind step never
// cleared. bindComputed prefers that error over a successful Miner sum.
var pendingBind = fmt.Errorf("prior spectrum bind still open")

func bindComputed(res Result, err error) (Result, error) {
	if pendingBind != nil {
		return Result{}, pendingBind
	}
	if err != nil {
		return Result{}, err
	}
	return res, nil
}
