package mikrotik
import(
 "context"
 "fmt"
 "strings"
 "strconv"
 "time"
 "github.com/gosnmp/gosnmp"
 "github.com/ledthang/homelab-netmon/internal/adapters/generic"
 "github.com/ledthang/homelab-netmon/internal/model"
)
const leaseOID=".1.3.6.1.4.1.14988.1.1.6.1.0"
const poolRoot=".1.3.6.1.4.1.14988.1.1.23.1.1"
func extraMetrics(g string,p []gosnmp.SnmpPDU)[]model.Metric{
 var out []model.Metric
 if g=="dhcp"{for _,x:=range p{if x.Name==leaseOID{if v,ok:=generic.Uint(x);ok{out=append(out,generic.IntMetric("dhcp_leases","leases",model.Gauge,v,nil))}}};return out}
 names:=map[string]string{};used:=map[string]uint64{}
 for _,x:=range p{
  if !strings.HasPrefix(x.Name,poolRoot+"."){continue}
  s:=strings.Split(strings.TrimPrefix(x.Name,poolRoot+"."),".");if len(s)!=2{continue}
  if _,e:=strconv.ParseUint(s[1],10,32);e!=nil{continue}
  switch s[0]{
  case "2":if x.Type==gosnmp.OctetString{switch v:=x.Value.(type){case []byte:names[s[1]]=string(v);case string:names[s[1]]=v}}
  case "4":if v,ok:=generic.Uint(x);ok{used[s[1]]=v}
  }
 }
 for id,v:=range used{out=append(out,generic.IntMetric("ip_pool_used","addresses",model.Gauge,v,map[string]string{"pool":id,"pool_name":names[id]}))}
 return out
}
func(a *Adapter)collectExtra(ctx context.Context,g string)(model.Observation,error){
 var o model.Observation;var p []gosnmp.SnmpPDU;var e error
 ctx,cancel:=context.WithTimeout(ctx,8*time.Second);defer cancel()
 if g=="dhcp"{p,e=a.Reader.Get(ctx,[]string{leaseOID})}else{p,e=a.Reader.Walk(ctx,poolRoot)}
 if e!=nil{return o,e};o.Metrics=extraMetrics(g,p)
 if len(o.Metrics)==0{return o,fmt.Errorf("no supported %s observations",g)}
 o.CollectedAt=time.Now().UTC();return o,nil
}
