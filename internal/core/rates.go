package core

import (
 "encoding/json"
 "math"
 "github.com/ledthang/homelab-netmon/internal/model"
)

func labelKey(l map[string]string)string{b,_:=json.Marshal(l);return string(b)}
func interfaceKey(m model.Metric)string{return m.Labels["if_index"]+"\x00"+m.Labels["interface"]}
func counterKey(m model.Metric)string{return m.Name+"\x00"+labelKey(m.Labels)}
func number(m model.Metric)(uint64,bool){if m.Integer==nil{return 0,false};return *m.Integer,true}

// DeriveRates never mutates the previous or current observation. No rate is
// emitted after failed polling, counter discontinuity, link changes or reset.
func DeriveRates(prev,cur model.Observation)model.Observation{
 dt:=cur.CollectedAt.Sub(prev.CollectedAt).Seconds()
 if dt<=0||dt>120{return cur}
 old:=map[string]model.Metric{}
 oldMeta:=map[string]uint64{};newMeta:=map[string]uint64{}
 for _,m:=range prev.Metrics{old[counterKey(m)]=m;if v,ok:=number(m);ok{oldMeta[interfaceKey(m)+"\x00"+m.Name]=v}}
 for _,m:=range cur.Metrics{if v,ok:=number(m);ok{newMeta[interfaceKey(m)+"\x00"+m.Name]=v}}
 out:=cur;out.Metrics=append([]model.Metric(nil),cur.Metrics...)
 for _,m:=range cur.Metrics{
  name:="";octets:=false;switch m.Name{case "interface_rx_bytes":name="interface_rx_rate";octets=true;case "interface_tx_bytes":name="interface_tx_rate";octets=true;case "interface_rx_unicast_packets","interface_tx_unicast_packets","interface_rx_multicast_packets","interface_tx_multicast_packets","interface_rx_broadcast_packets","interface_tx_broadcast_packets","interface_rx_errors","interface_tx_errors","interface_rx_discards","interface_tx_discards":name=m.Name+"_rate";default:continue}
  if m.Kind!=model.Counter{continue}
  p,ok:=old[counterKey(m)];if !ok||p.Kind!=model.Counter{continue}
  a,aok:=number(p);b,bok:=number(m);if !aok||!bok{continue}
  k:=interfaceKey(m)+"\x00"
  changed:=false
  for _,n:=range []string{"interface_counter_discontinuity","interface_last_change","interface_admin_status","interface_oper_status"}{x,xok:=oldMeta[k+n];y,yok:=newMeta[k+n];if xok!=yok||(xok&&x!=y){changed=true}}
  if changed{continue}
  if v,ok:=newMeta[k+"interface_oper_status"];ok&&v!=1{continue}
  speed,known:=newMeta[k+"interface_speed"];oldSpeed,oldKnown:=oldMeta[k+"interface_speed"]
  if known!=oldKnown||(known&&speed!=oldSpeed){continue}
  var delta uint64
  switch m.Labels["counter_bits"]{
  case "64":
   if b<a{continue};delta=b-a
  case "32":
   if a>math.MaxUint32||b>math.MaxUint32||!known||speed==0{continue}
   // A full revolution must be impossible over the sample interval.
   if float64(speed)*dt/8>=4294967296{continue}
   // For packet counters, use a conservative minimum of one byte per event.
   // Do not infer wrap on error/discard counters: reset semantics are vendor dependent.
   if !octets&&b<a{continue}
   if b>=a{delta=b-a}else{
    // Require unchanged, present discontinuity and link-change indicators;
    // even then a device that fails to report a reset cannot be distinguished.
    if _,ok:=newMeta[k+"interface_counter_discontinuity"];!ok{continue}
    if _,ok:=newMeta[k+"interface_last_change"];!ok{continue}
    delta=4294967296-a+b
   }
  default:continue
  }
  rate:=float64(delta)/dt;unit:="packets_per_second"
  if !octets&&known&&speed>0&&rate>float64(speed)/8{continue}
  if octets{rate*=8;unit="bits_per_second";if known&&speed>0&&rate>float64(speed)*1.05{continue}}
  labels:=map[string]string{"if_index":m.Labels["if_index"],"interface":m.Labels["interface"]}
  out.Metrics=append(out.Metrics,model.Metric{Name:name,Unit:unit,Kind:model.Gauge,Number:&rate,Labels:labels})
 }
 return out
}
