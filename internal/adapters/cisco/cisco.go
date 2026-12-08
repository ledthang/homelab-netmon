package cisco
import (
 "context"
 "fmt"
 "strings"
 "time"
 "github.com/ledthang/homelab-netmon/internal/adapters/generic"
 "github.com/ledthang/homelab-netmon/internal/model"
)
type Adapter struct{*generic.Adapter; Enrichment bool}
func(a *Adapter) Discover(ctx context.Context)(model.DeviceInfo,error){d,e:=a.Adapter.Discover(ctx);d.Adapter="cisco";return d,e}
func(a *Adapter) Groups()[]model.Group{g:=append(a.Adapter.Groups(),model.Group{Name:"poe",Interval:60*time.Second},model.Group{Name:"cpu",Interval:30*time.Second});if a.Enrichment{for _,n:=range []string{"memory","temperature","poe_ports","poe_port_power"}{g=append(g,model.Group{Name:n,Interval:120*time.Second,Optional:true})}};return g}
func(a *Adapter) Collect(ctx context.Context,g string)(model.Observation,error){
 o:=model.Observation{}
 switch g{
 case "poe":
  const root=".1.3.6.1.2.1.105.1.3.1"
  p,e:=a.Reader.Walk(ctx,root);if e!=nil{return o,e}
  for _,x:=range p{if !strings.HasPrefix(x.Name,root+"."){continue};s:=strings.Split(strings.TrimPrefix(x.Name,root+"."),".");if len(s)!=3||s[0]!="1"{continue};v,ok:=generic.Uint(x);if !ok{continue};n:="";switch s[1]{case "2":n="poe_budget";case "4":n="poe_consumption"};if n!=""{o.Metrics=append(o.Metrics,generic.IntMetric(n,"watts",model.Gauge,v,map[string]string{"pse_group":s[2]}))}}
 case "cpu":
  const root=".1.3.6.1.4.1.9.9.109.1.1.1.1.8"
  p,e:=a.Reader.Walk(ctx,root);if e!=nil{return o,e};for _,x:=range p{if !strings.HasPrefix(x.Name,root+"."){continue};if v,ok:=generic.Uint(x);ok&&v<=100{o.Metrics=append(o.Metrics,generic.IntMetric("cpu_load_5min","percent",model.Gauge,v,map[string]string{"processor":strings.TrimPrefix(x.Name,root+".")}))}}
 case "memory","temperature","poe_ports","poe_port_power":
  return a.collectExtra(ctx,g)
 default:return a.Adapter.Collect(ctx,g)
 }
 if len(o.Metrics)==0{return o,fmt.Errorf("no supported %s observations",g)};o.CollectedAt=time.Now().UTC();return o,nil
}
