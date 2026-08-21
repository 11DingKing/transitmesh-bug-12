package chuteclaim

type Coordinator struct{ claims *BatchClaims }

func NewCoordinator() *Coordinator {
	return &Coordinator{claims: NewBatchClaims(ClaimPolicy{Mode: "cached", HookEnabled: true})}
}
func (c *Coordinator) Claim(station, batch string) bool  { return c.claims.Claim(station, batch) }
func (c *Coordinator) Owner(batch string) (string, bool) { return c.claims.Owner(batch) }
func (c *Coordinator) SetBarrier(fn func())              { c.claims.BeforeStore = fn }
