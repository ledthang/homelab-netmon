package generic

import (
 "context"
 "fmt"
 "strings"
 "time"
 "github.com/gosnmp/gosnmp"
 "github.com/ledthang/homelab-netmon/internal/model"
 "github.com/ledthang/homelab-netmon/internal/transport/snmp"
)

const system=".1.3.6.1.2.1.1"
const ifTable=".1.3.6.1.2.1.2.2.1"
const ifXTable=".1.3.6.1.2.1.31.1.1.1"

type Adapter struct { Reader snmp.Reader; ID string }
func(a *Adapter) Close()error{return nil}
func(a *Adapter) Groups()[]model.Group{return []model.Group{{Name:"system",Interval:30*time.Second},{Name:"interfaces",Interval:15*time.Second}}}
func str(p gosnmp.SnmpPDU)string{switch x:=p.Value.(type){case []byte:return string(x);case string:return x};return ""}
func Uint(p gosnmp.SnmpPDU)(uint64,bool){switch p.Type{case gosnmp.Integer,gosnmp.Counter32,gosnmp.Counter64,gosnmp.Gauge32,gosnmp.TimeTicks,gosnmp.Uinteger32:default:return 0,false};n:=gosnmp.ToBigInt(p.Value);return n.Uint64(),n.Sign()>=0&&n.BitLen()<=64}
func IntMetric(name,unit string,kind model.Kind,n uint64,labels map[string]string)model.Metric{return model.Metric{Name:name,Unit:unit,Kind:kind,Integer:&n,Labels:labels}}
func(a *Adapter) Discover(ctx context.Context)(model.DeviceInfo,error){
 p,e:=a.Reader.Get(ctx,[]string{system+".1.0",system+".5.0"});if e!=nil{return model.DeviceInfo{},e}
 d:=model.DeviceInfo{ID:a.ID,Adapter:"generic"};for _,x:=range p{switch x.Name{case system+".1.0":d.Description=str(x);case system+".5.0":d.Name=str(x)}}
 if d.Description==""&&d.Name==""{return d,fmt.Errorf("missing system identity")};return d,nil
}
func(a *Adapter) Collect(ctx context.Context,group string)(model.Observation,error){
 o:=model.Observation{}
 switch group{
 case "system":
  p,e:=a.Reader.Get(ctx,[]string{system+".3.0"});if e!=nil{return o,e};for _,x:=range p{if x.Name==system+".3.0"{if v,ok:=Uint(x);ok{o.Metrics=append(o.Metrics,IntMetric("uptime","centiseconds",model.Gauge,v,nil))}}}
 case "interfaces":
  base,e:=a.Reader.Walk(ctx,ifTable);if e!=nil{return o,e}
  ext,e:=a.Reader.Walk(ctx,ifXTable);if e!=nil{return o,e}
  o.Metrics=Interfaces(base,ext)
 default:return o,fmt.Errorf("unknown group")
 }
 if len(o.Metrics)==0{return o,fmt.Errorf("no supported observations")}
 o.CollectedAt=time.Now().UTC();return o,nil
}
func rows(p []gosnmp.SnmpPDU,root string)map[string]map[string]gosnmp.SnmpPDU{
 out:=map[string]map[string]gosnmp.SnmpPDU{}
 for _,v:=range p{if !strings.HasPrefix(v.Name,root+"."){continue};parts:=strings.Split(strings.TrimPrefix(v.Name,root+"."),".");if len(parts)!=2{continue};if out[parts[1]]==nil{out[parts[1]]=map[string]gosnmp.SnmpPDU{}};out[parts[1]][parts[0]]=v};return out
}
func Interfaces(base,ext []gosnmp.SnmpPDU)[]model.Metric{
 b,x:=rows(base,ifTable),rows(ext,ifXTable);out:=[]model.Metric{}
 for id,row:=range b{
  name:=str(x[id]["1"]);if name==""{name=str(row["2"])}
  labels:=map[string]string{"if_index":id,"interface":name}
  add:=func(n,u string,k model.Kind,p gosnmp.SnmpPDU){if v,ok:=Uint(p);ok{out=append(out,IntMetric(n,u,k,v,labels))}}
  for col,n:=range map[string]string{"7":"interface_admin_status","8":"interface_oper_status","3":"interface_type","4":"interface_mtu","9":"interface_last_change"}{add(n,"",model.Gauge,row[col])}
  if high,ok:=Uint(x[id]["15"]);ok&&high>0{out=append(out,IntMetric("interface_speed","bits_per_second",model.Gauge,high*1000000,labels))}else if low,ok:=Uint(row["5"]);ok&&low>0&&low<4294967295{out=append(out,IntMetric("interface_speed","bits_per_second",model.Gauge,low,labels))}
  for _,v:=range []struct{hc,legacy,name string}{{"6","10","interface_rx_bytes"},{"10","16","interface_tx_bytes"},{"7","11","interface_rx_unicast_packets"},{"11","17","interface_tx_unicast_packets"}}{
   p:=x[id][v.hc];if p.Type!=gosnmp.Counter64{p=row[v.legacy]};if p.Type==gosnmp.Counter32||p.Type==gosnmp.Counter64{l:=map[string]string{"if_index":id,"interface":name,"counter_bits":"32"};if p.Type==gosnmp.Counter64{l["counter_bits"]="64"};if n,ok:=Uint(p);ok{out=append(out,IntMetric(v.name,"",model.Counter,n,l))}}
  }
  // IF-MIB HC multicast/broadcast counters; legacy ifXTable counters are Counter32.
  for _,v:=range []struct{hc,legacy,name string}{{"8","2","interface_rx_multicast_packets"},{"9","3","interface_rx_broadcast_packets"},{"12","4","interface_tx_multicast_packets"},{"13","5","interface_tx_broadcast_packets"}}{
   p:=x[id][v.hc];if p.Type!=gosnmp.Counter64{p=x[id][v.legacy]};if p.Type!=gosnmp.Counter32&&p.Type!=gosnmp.Counter64{continue};bits:="32";if p.Type==gosnmp.Counter64{bits="64"};if n,ok:=Uint(p);ok{out=append(out,IntMetric(v.name,"packets",model.Counter,n,map[string]string{"if_index":id,"interface":name,"counter_bits":bits}))}
  }
  for col,n:=range map[string]string{"13":"interface_rx_discards","14":"interface_rx_errors","19":"interface_tx_discards","20":"interface_tx_errors"}{p:=row[col];if p.Type==gosnmp.Counter32{if v,ok:=Uint(p);ok{l:=map[string]string{"if_index":id,"interface":name,"counter_bits":"32"};out=append(out,IntMetric(n,"packets",model.Counter,v,l))}}}
  add("interface_counter_discontinuity","centiseconds",model.Gauge,x[id]["19"])
 }
 return out
}
