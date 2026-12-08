package core

import (
 "math"
 "github.com/ledthang/homelab-netmon/internal/model"
)

// DeriveUtilization uses the rate and link capacity from the same snapshot.
// Unknown speed, invalid values and down interfaces do not produce percentages.
// Logical interface capacity is device-reported, not a measured physical limit.
func DeriveUtilization(obs model.Observation) model.Observation {
 speeds:=map[string]uint64{}
 status:=map[string]uint64{}
 for _,m:=range obs.Metrics {
  if m.Integer==nil||m.Labels["if_index"]==""{continue}
  switch m.Name{
  case "interface_speed":speeds[interfaceKey(m)]=*m.Integer
  case "interface_oper_status":status[interfaceKey(m)]=*m.Integer
  }
 }
 out:=obs
 out.Metrics=append([]model.Metric(nil),obs.Metrics...)
 for _,m:=range obs.Metrics {
  var name string
  switch m.Name {
  case "interface_rx_rate":name="interface_rx_utilization"
  case "interface_tx_rate":name="interface_tx_utilization"
  default:continue
  }
  if m.Kind!=model.Gauge||m.Labels["if_index"]==""{continue}
  k:=interfaceKey(m);s:=speeds[k]
  if s==0||status[k]!=1{continue}
  var rate float64
  if m.Number!=nil{rate=*m.Number}else if m.Integer!=nil{rate=float64(*m.Integer)}else{continue}
  if math.IsNaN(rate)||math.IsInf(rate,0)||rate<0||rate>float64(s)*1.05{continue}
  value:=rate/float64(s)*100
  out.Metrics=append(out.Metrics,model.Metric{Name:name,Unit:"percent",Kind:model.Gauge,Number:&value,Labels:m.Labels})
 }
 return out
}
