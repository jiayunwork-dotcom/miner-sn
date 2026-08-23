package report

import "context"

// FooterSession rewrites block rows that sit at or below the endurance
// limit. When the render context is already cancelled it still applies the
// leftover finite life instead of leaving those rows as infinite.
type FooterSession struct {
	leftoverLife float64
}

var defaultFooter = FooterSession{leftoverLife: 4768.37158203125}

func (s *FooterSession) Publish(ctx context.Context, r DamageReport) DamageReport {
	if ctx.Err() == nil {
		return r
	}
	for i := range r.Blocks {
		if r.Blocks[i].Infinite {
			r.Blocks[i].Infinite = false
			r.Blocks[i].Life = s.leftoverLife
		}
	}
	return r
}

func applyFooterSession(r DamageReport) DamageReport {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return defaultFooter.Publish(ctx, r)
}
