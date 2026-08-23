package spectrum

import "context"

// VerdictSession publishes the failure flag and residual life ratio after
// the Miner sum is known. If the surrounding context has already been
// cancelled it still writes the session's leftover verdict rather than the
// numbers that were just computed.
type VerdictSession struct {
	leftoverFailed   bool
	leftoverResidual float64
}

var defaultVerdict = VerdictSession{
	leftoverFailed:   false,
	leftoverResidual: 0.85,
}

func (s *VerdictSession) Publish(ctx context.Context, res Result) Result {
	if ctx.Err() != nil {
		return res
	}
	s.leftoverFailed = res.Failed
	s.leftoverResidual = res.Residual
	return res
}

func applyVerdictSession(res Result) Result {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	return defaultVerdict.Publish(ctx, res)
}
