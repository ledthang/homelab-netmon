package aruba

import (
 "context"
 "fmt"
 "strconv"
 "strings"
 "time"
 "github.com/gosnmp/gosnmp"
 "github.com/ledthang/homelab-netmon/internal/adapters/generic"
 "github.com/ledthang/homelab-netmon/internal/model"
)
const radioRoot=".1.3.6.1.4.1.14823.2.3.3.1.2.2.1"
type Adapter struct{*generic.Adapter; Enrichment bool}
func(a *Adapter) Discover(ctx context.Context)(model.DeviceInfo,error){d,e:=a.Adapter.Discover(ctx);d.Adapter="aruba";return d,e}
func(a *Adapter) Groups()[]model.Group{
 g:=a.Adapter.Groups();if a.Enrichment{g=append(g,model.Group{Name:"radios",Interval:60*time.Second,Optional:true})};return g
}
func radioMetrics(p []gosnmp.SnmpPDU)[]model.Metric{
 var out []model.Metric
 for _,x:=range p{
  if !strings.HasPrefix(x.Name,radioRoot+"."){continue}
  s:=strings.Split(strings.TrimPrefix(x.Name,radioRoot+"."),".")
  if len(s)!=8{continue}
  mac:=make([]string,6);valid:=true
  for i:=0;i<6;i++{v,e:=strconv.ParseUint(s[i+1],10,8);if e!=nil{valid=false;break};mac[i]=fmt.Sprintf("%02x",v)}
  if _,e:=strconv.ParseUint(s[7],10,32);e!=nil{valid=false}
  if !valid{continue}
  l:=map[string]string{"ap":strings.Join(mac,":"),"radio":s[7]}
  if s[0]=="6"&&x.Type==gosnmp.Integer{
   n:=gosnmp.ToBigInt(x.Value);if n.IsInt64(){v:=n.Int64();if v>0&&v<=150{v=-v};if v>=-150&&v<0{f:=float64(v);out=append(out,model.Metric{Name:"radio_noise_floor",Unit:"dBm",Kind:model.Gauge,Number:&f,Labels:l})}};continue
  }
  v,ok:=generic.Uint(x);if !ok{continue}
  name,unit:="",""
  switch s[0]{
  case "7":if v<=100{name,unit="radio_utilization_4s","percent"}
  case "8":if v<=100{name,unit="radio_utilization_64s","percent"}
  case "20":if v==1||v==2{name,unit="radio_status","state"}
  case "21":name,unit="radio_clients","clients"
  }
  if name!=""{out=append(out,generic.IntMetric(name,unit,model.Gauge,v,l))}
 }
 return out
}
func(a *Adapter) Collect(ctx context.Context,g string)(model.Observation,error){
 if g!="radios"{return a.Adapter.Collect(ctx,g)}
 var o model.Observation
 ctx,cancel:=context.WithTimeout(ctx,8*time.Second);defer cancel()
 p,e:=a.Reader.Walk(ctx,radioRoot);if e!=nil{return o,e}
 o.Metrics=radioMetrics(p);if len(o.Metrics)==0{return o,fmt.Errorf("no supported radio observations")}
 o.CollectedAt=time.Now().UTC();return o,nil
}
