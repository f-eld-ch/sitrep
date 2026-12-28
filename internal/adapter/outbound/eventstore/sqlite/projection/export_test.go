package projection

import "context"

// RunRetentionOnce runs one retention pass, as the hourly ticker does.
func (p *Projector) RunRetentionOnce(ctx context.Context) error { return p.runRetentionOnce(ctx) }
