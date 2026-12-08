package core
import("context";"time";"github.com/ledthang/homelab-netmon/internal/adapter";"github.com/ledthang/homelab-netmon/internal/model")
// RunTriggered serializes local cache-only aggregation. A periodic check also
// expires stale members even if their collectors stop publishing.
func RunTriggered(ctx context.Context,a adapter.Adapter,c *Cache,trigger <-chan struct{},sink func(string,model.Observation)){
 ticker:=time.NewTicker(15*time.Second);defer ticker.Stop()
 for {
  select{case <-ctx.Done():return;case <-trigger:case <-ticker.C:}
  now:=time.Now();o,e:=a.Collect(ctx,"dns");c.Update("dns",now,o,e)
  if e==nil&&sink!=nil{sink("dns",o)}
 }
}
