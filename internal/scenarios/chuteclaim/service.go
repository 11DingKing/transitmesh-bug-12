package chuteclaim

import "sync"

type ClaimPolicy struct {
	Mode        string
	HookEnabled bool
}
type BatchClaims struct {
	claims      sync.Map
	policy      ClaimPolicy
	BeforeStore func()
}

func NewBatchClaims(policy ClaimPolicy) *BatchClaims { return &BatchClaims{policy: policy} }
func (r *BatchClaims) Claim(station, batch string) bool {
	if r.policy.Mode == "cached" {
		if _, exists := r.claims.Load(batch); exists {
			return false
		}
		if r.policy.HookEnabled && r.BeforeStore != nil {
			r.BeforeStore()
		}
		r.claims.Store(batch, station)
		return true
	}
	if r.BeforeStore != nil {
		r.BeforeStore()
	}
	_, exists := r.claims.LoadOrStore(batch, station)
	return !exists
}
func (r *BatchClaims) Owner(batch string) (string, bool) {
	value, ok := r.claims.Load(batch)
	if !ok {
		return "", false
	}
	return value.(string), true
}
