package se109p

import (
 "strings"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)

// One tracker per adapter; the scheduler serializes group collection.
type packetTracker struct {
 samples map[string]packetSample
 lastPorts time.Time
 uptime uint64
 links [9]uint64
 epochs [9]uint64
 havePorts bool
}
type packetSample struct {
 at time.Time
 values map[string]uint64
 epochs [9]uint64
 rates []model.Metric
}
func (p *packetTracker) invalidate(group string) {
 delete(p.samples,group)
 if group=="ports"{delete(p.samples,"details");p.havePorts=false}
}
func (p *packetTracker) apply(group string,v envelope,o *model.Observation) {
 s:=v.Snapshot
 g,ok:=v.Groups["ports"]
 if !ok||!g.Healthy||g.LastSuccess.IsZero()||len(s.Ports.State)<9||len(s.Ports.Spd_act)<9||
 g.LastSuccess.After(time.Now().Add(10*time.Second))||time.Since(g.LastSuccess)>45*time.Second {
  p.invalidate("ports");return
 }
 if p.samples==nil{p.samples=map[string]packetSample{}}
 if !p.havePorts||g.LastSuccess.Before(p.lastPorts)||s.UptimeSeconds<p.uptime {
  clear(p.samples);p.havePorts=false
 }
 if !p.havePorts||g.LastSuccess.After(p.lastPorts){
  for i:=0;i<9;i++{
   link:=s.Ports.Spd_act[i]
   if s.Ports.State[i]==0||link<2||link>8{link=0}
   if !p.havePorts||p.links[i]!=link{p.epochs[i]++}
   p.links[i]=link
  }
  p.lastPorts=g.LastSuccess;p.uptime=s.UptimeSeconds;p.havePorts=true
 }
 // Detailed pages may be older than the current port snapshot. Never
 // combine a newly observed link epoch with a cached previous rate.
 old,exists:=p.samples[group]
 cur:=packetSample{at:o.CollectedAt,values:map[string]uint64{},epochs:p.epochs}
 if exists&&cur.at.Equal(old.at){
  for _,m:=range old.rates{
   i:=portIndex(m)
   if i>=0&&p.links[i]!=0&&old.epochs[i]==p.epochs[i]{o.Metrics=append(o.Metrics,m)}
  }
  return
 }
 dt:=cur.at.Sub(old.at).Seconds()
 speeds:=[]uint64{0,0,10,10,100,100,1000,2500,10000}
 for _,m:=range o.Metrics{
  if m.Integer==nil||!strings.HasSuffix(m.Name,"_packets_raw"){continue}
  i:=portIndex(m);if i<0{continue}
  key:=m.Name+"\x00"+m.Labels["if_index"]
  b:=*m.Integer;cur.values[key]=b
  a,ok:=old.values[key]
  if !exists||!ok||dt<=0||dt>120||p.links[i]==0||old.epochs[i]!=cur.epochs[i]||b<a{continue}
  // No wrap inference: width unknown. Bound even malformed packet events
  // conservatively by one byte/event; cannot detect unreported resets.
  limit:=float64(speeds[p.links[i]])*1e6/8
  rate:=float64(b-a)/dt
  if rate>limit{continue}
  cur.rates=append(cur.rates,model.Metric{Name:strings.TrimSuffix(m.Name,"_raw")+"_rate",Unit:"packets_per_second",Kind:model.Gauge,Number:&rate,Labels:m.Labels})
 }
 p.samples[group]=cur
 o.Metrics=append(o.Metrics,cur.rates...)
}
func portIndex(m model.Metric)int{
 s:=m.Labels["if_index"];if len(s)!=1||s[0]<'1'||s[0]>'9'{return -1};return int(s[0]-'1')
}
