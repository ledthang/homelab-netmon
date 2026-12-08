package core

import (
 "context"
 "fmt"
 "time"
 "github.com/ledthang/homelab-netmon/internal/adapter"
 "github.com/ledthang/homelab-netmon/internal/model"
)

// Run serializes each device's groups. One Run per device; shared semaphore bounds concurrency.
func Run(ctx context.Context,a adapter.Adapter,c *Cache,slots chan struct{},timeout time.Duration, sinks ...func(string,model.Observation))error{
 groups:=a.Groups();if len(groups)==0||timeout<=0{return fmt.Errorf("invalid scheduler settings")}
 due:=map[string]time.Time{};for _,g:=range groups{if g.Name==""||g.Interval<time.Second{return fmt.Errorf("invalid group")};if _,ok:=due[g.Name];ok{return fmt.Errorf("duplicate group")};due[g.Name]=time.Time{}}
 for {
  for _,g:=range groups{
   if ctx.Err()!=nil{return ctx.Err()};if time.Now().Before(due[g.Name]){continue}
   select{case slots<-struct{}{}:case <-ctx.Done():return ctx.Err()}
   start:=time.Now();poll,cancel:=context.WithTimeout(ctx,timeout);o,e:=a.Collect(poll,g.Name);cancel();<-slots
   c.Update(g.Name,start,o,e);if e==nil{v:=c.Snapshot()[g.Name];if v.Observation!=nil{for _,sink:=range sinks{sink(g.Name,*v.Observation)}}};next:=start.Add(g.Interval);if !next.After(time.Now()){next=time.Now().Add(g.Interval)};due[g.Name]=next
  }
  next:=time.Now().Add(time.Hour);for _,d:=range due{if d.Before(next){next=d}}
  timer:=time.NewTimer(time.Until(next));select{case <-timer.C:case <-ctx.Done():timer.Stop();return ctx.Err()}
 }
}
