package mikrotik

import (
 "context"
 "fmt"
 "strings"
 "time"
 "github.com/gosnmp/gosnmp"
 "github.com/ledthang/homelab-netmon/internal/adapters/generic"
 "github.com/ledthang/homelab-netmon/internal/model"
)
type Adapter struct { *generic.Adapter; Enrichment bool }
func(a *Adapter) Discover(ctx context.Context)(model.DeviceInfo,error){d,e:=a.Adapter.Discover(ctx);d.Adapter="mikrotik";return d,e}
func(a *Adapter) Groups()[]model.Group{g:=append(a.Adapter.Groups(),model.Group{Name:"resources",Interval:30*time.Second});if a.Enrichment{g=append(g,model.Group{Name:"dhcp",Interval:60*time.Second,Optional:true},model.Group{Name:"ip_pools",Interval:120*time.Second,Optional:true})};return g}
func(a *Adapter) Collect(ctx context.Context,g string)(model.Observation,error){
 if g=="dhcp"||g=="ip_pools"{return a.collectExtra(ctx,g)}
 if g!="resources"{return a.Adapter.Collect(ctx,g)}
 o:=model.Observation{}
 cpu,e:=a.Reader.Walk(ctx,".1.3.6.1.2.1.25.3.3.1.2");if e!=nil{return o,e}
 for _,p:=range cpu{if v,ok:=generic.Uint(p);ok&&v<=100{parts:=strings.Split(p.Name,".");o.Metrics=append(o.Metrics,generic.IntMetric("cpu_load","percent",model.Gauge,v,map[string]string{"core":parts[len(parts)-1]}))}}
 const root=".1.3.6.1.2.1.25.2.3.1"
 storage,e:=a.Reader.Walk(ctx,root);if e!=nil{return o,e}
 rows:=map[string]map[string]gosnmp.SnmpPDU{}
 for _,p:=range storage{if !strings.HasPrefix(p.Name,root+"."){continue};s:=strings.Split(strings.TrimPrefix(p.Name,root+"."),".");if len(s)!=2{continue};if rows[s[1]]==nil{rows[s[1]]=map[string]gosnmp.SnmpPDU{}};rows[s[1]][s[0]]=p}
 for idx,r:=range rows{typ,ok:=r["2"].Value.(string);if !ok{continue};kind:="";switch strings.TrimPrefix(typ,"."){case "1.3.6.1.2.1.25.2.1.2":kind="ram";case "1.3.6.1.2.1.25.2.1.4":kind="disk"};if kind==""{continue};unit,u:=generic.Uint(r["4"]);size,s:=generic.Uint(r["5"]);used,v:=generic.Uint(r["6"]);if !u||!s||!v||unit==0||used>size||size>^uint64(0)/unit{continue};l:=map[string]string{"storage":idx,"type":kind};o.Metrics=append(o.Metrics,generic.IntMetric("storage_total","bytes",model.Gauge,unit*size,l),generic.IntMetric("storage_used","bytes",model.Gauge,unit*used,l))}
 if len(o.Metrics)==0{return o,fmt.Errorf("no resource observations")};o.CollectedAt=time.Now().UTC();return o,nil
}
