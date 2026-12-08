package adguardhome

import("context";"fmt";"math";"time";"github.com/ledthang/homelab-netmon/internal/model")

type Member struct{ID string; Snapshot func()map[string]model.GroupState}
type Cluster struct{ID string;WindowHours int;Members []Member}
func(c *Cluster) Close()error{return nil}
func(c *Cluster) Discover(context.Context)(model.DeviceInfo,error){return model.DeviceInfo{ID:c.ID,Adapter:"adguardhome_cluster"},nil}
func(c *Cluster) Groups()[]model.Group{return []model.Group{{Name:"dns",Interval:Interval}}}
func fresh(s model.GroupState,now time.Time)bool{return s.Healthy&&s.Observation!=nil&&!s.LastSuccess.IsZero()&&!s.LastSuccess.After(now)&&now.Sub(s.LastSuccess)<=Freshness}
func integer(o *model.Observation,n string)(uint64,bool){for _,m:=range o.Metrics{if m.Name==n&&m.Integer!=nil{return *m.Integer,true}};return 0,false}
func number(o *model.Observation,n string)(float64,bool){for _,m:=range o.Metrics{if m.Name==n&&m.Number!=nil{return *m.Number,true}};return 0,false}
func(c *Cluster) Collect(_ context.Context,g string)(model.Observation,error){
 if g!="dns"{return model.Observation{},fmt.Errorf("unknown cluster group")}
 now:=time.Now().UTC();o:=model.Observation{CollectedAt:now}
 var details []*Detail
 var queries,blocked,online,covered uint64;var weighted float64;latencyComplete:=true
 for _,m:=range c.Members{
  states:=m.Snapshot();status:=states["status"];s:=states["dns"]
  if !fresh(status,now){continue};running,ok:=integer(status.Observation,"dns_running");if !ok||running!=1{continue};online++
  if !fresh(s,now){continue};w,wok:=integer(s.Observation,"dns_window_seconds");q,qok:=integer(s.Observation,"dns_queries");b,bok:=integer(s.Observation,"dns_blocked_filtering")
  if !wok||w!=uint64(c.WindowHours)*3600||!qok||!bok||b>q{continue}
  if math.MaxUint64-queries<q||math.MaxUint64-blocked<b{return o,fmt.Errorf("cluster total overflow")}
  queries+=q;blocked+=b;covered++;if d,ok:=s.Observation.Detail.(*Detail);ok{details=append(details,d)}
  if q>0{v,ok:=number(s.Observation,"dns_avg_processing_ms");if !ok{latencyComplete=false}else{weighted+=v*float64(q)}}
 }
 total:=uint64(len(c.Members))
 o.Metrics=[]model.Metric{gauge("dns_nodes_configured","nodes",total),gauge("dns_nodes_online","nodes",online),gauge("dns_nodes_covered","nodes",covered),gauge("dns_cluster_complete","state",flag(total>0&&covered==total))}
 // Partial totals are omitted rather than silently falling when a node fails.
 o.Detail=mergeDetails(details,c.WindowHours,total>0&&uint64(len(details))==total)
 if total>0&&covered==total{
  o.Metrics=append(o.Metrics,gauge("dns_window_seconds","seconds",uint64(c.WindowHours)*3600),gauge("dns_queries","queries",queries),gauge("dns_blocked_filtering","queries",blocked))
  o.Metrics=append(o.Metrics,real("dns_window_avg_qps","queries/s",float64(queries)/float64(c.WindowHours*3600)))
  if queries>0{o.Metrics=append(o.Metrics,real("dns_block_ratio","percent",100*float64(blocked)/float64(queries)));if latencyComplete{o.Metrics=append(o.Metrics,real("dns_avg_processing_ms","milliseconds",weighted/float64(queries)))}}
 }
 return o,nil
}
