package core

import (
 "sync"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)

type Cache struct {
 // OnUpdate is configured before polling starts and must not block.
 OnUpdate func()
 mu sync.RWMutex
 groups map[string]model.GroupState
}

// Update assumes observations are immutable after publication.
func (c *Cache) Update(group string, at time.Time, obs model.Observation, err error) {
 c.mu.Lock()
 defer func(){c.mu.Unlock();if c.OnUpdate!=nil{c.OnUpdate()}}()
 if c.groups == nil { c.groups = make(map[string]model.GroupState) }
 g := c.groups[group]
 g.Attempts++
 g.LastAttempt = at
 wasHealthy := g.Healthy
 g.Healthy = err == nil
 if err != nil { g.Errors++ } else {
  if wasHealthy && g.Observation != nil { obs=DeriveRates(*g.Observation,obs) }
  obs = DeriveUtilization(obs)
  g.LastSuccess = obs.CollectedAt
  g.Observation = &obs
 }
 c.groups[group] = g
}

func (c *Cache) Snapshot() map[string]model.GroupState {
 c.mu.RLock()
 defer c.mu.RUnlock()
 out := make(map[string]model.GroupState,len(c.groups))
 for k,v := range c.groups { out[k] = v }
 return out
}
