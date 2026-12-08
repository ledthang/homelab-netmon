package cisco

import (
 "context"
 "fmt"
 "strings"
 "strconv"
 "time"
 "github.com/gosnmp/gosnmp"
 "github.com/ledthang/homelab-netmon/internal/adapters/generic"
 "github.com/ledthang/homelab-netmon/internal/model"
)

const memoryRoot=".1.3.6.1.4.1.9.9.48.1.1.1"
const temperatureRoot=".1.3.6.1.4.1.9.9.13.1.3.1"
const poePortRoot=".1.3.6.1.2.1.105.1.1.1"
const poePowerRoot=".1.3.6.1.4.1.9.9.402.1.2.1"

func tableRows(p []gosnmp.SnmpPDU, root string, indexCount int)map[string]map[string]gosnmp.SnmpPDU{
 out:=map[string]map[string]gosnmp.SnmpPDU{}
 for _,v:=range p{
  if !strings.HasPrefix(v.Name,root+"."){continue}
  parts:=strings.Split(strings.TrimPrefix(v.Name,root+"."),".")
  if len(parts)!=indexCount+1{continue}
  valid:=true
  for _,x:=range parts{if _,e:=strconv.ParseUint(x,10,32);e!=nil{valid=false}}
  if !valid{continue}
  k:=strings.Join(parts[1:],".")
  if out[k]==nil{out[k]=map[string]gosnmp.SnmpPDU{}}
  out[k][parts[0]]=v
 }
 return out
}
func description(p gosnmp.SnmpPDU)string{
 if p.Type!=gosnmp.OctetString{return ""}
 switch v:=p.Value.(type){case []byte:return strings.TrimSpace(string(v));case string:return strings.TrimSpace(v)}
 return ""
}
func extraMetrics(group string,p []gosnmp.SnmpPDU)[]model.Metric{
 var out []model.Metric
 add:=func(n,u string,v uint64,l map[string]string){out=append(out,generic.IntMetric(n,u,model.Gauge,v,l))}
 real:=func(n,u string,v float64,l map[string]string){out=append(out,model.Metric{Name:n,Unit:u,Kind:model.Gauge,Number:&v,Labels:l})}
 switch group{
 case "memory":
  for id,row:=range tableRows(p,memoryRoot,1){
   if valid,ok:=generic.Uint(row["4"]);ok&&valid!=1{continue}
   used,uok:=generic.Uint(row["5"]);free,fok:=generic.Uint(row["6"])
   if !uok||!fok||used>^uint64(0)-free{continue}
   l:=map[string]string{"pool":id,"pool_name":description(row["2"])}
   add("memory_pool_used","bytes",used,l);add("memory_pool_free","bytes",free,l);add("memory_pool_total","bytes",used+free,l)
  }
 case "temperature":
  for id,row:=range tableRows(p,temperatureRoot,1){
   l:=map[string]string{"sensor":id,"sensor_name":description(row["2"])}
   state,ok:=generic.Uint(row["6"]);if ok{add("temperature_state","state",state,l)}
   // notPresent(5) and notFunctioning(6) are not valid temperatures.
   if ok&&(state==5||state==6){continue}
   if v,ok:=generic.Uint(row["3"]);ok{add("temperature_celsius","celsius",v,l)}
   if v,ok:=generic.Uint(row["4"]);ok{add("temperature_threshold_celsius","celsius",v,l)}
  }
 case "poe_ports","poe_port_power":
  root:=poePortRoot;if group=="poe_port_power"{root=poePowerRoot}
  for id,row:=range tableRows(p,root,2){
   ix:=strings.Split(id,".")
   // PSE table index is NOT ifIndex; retain both native identity components.
   l:=map[string]string{"pse_group":ix[0],"pse_port":ix[1]}
   if group=="poe_ports"{
    for col,n:=range map[string]string{"3":"pse_port_admin","6":"pse_port_detection","10":"pse_port_class"}{if v,ok:=generic.Uint(row[col]);ok{add(n,"state",v,l)}}
   }else{
    for col,n:=range map[string]string{"7":"pse_port_allocated","9":"pse_port_consumption"}{if v,ok:=generic.Uint(row[col]);ok{real(n,"watts",float64(v)/1000,l)}}
   }
  }
 }
 return out
}
func(a *Adapter)collectExtra(ctx context.Context,g string)(model.Observation,error){
 var o model.Observation
 roots:=map[string]string{"memory":memoryRoot,"temperature":temperatureRoot,"poe_ports":poePortRoot,"poe_port_power":poePowerRoot}
 root,ok:=roots[g];if !ok{return o,fmt.Errorf("unknown enrichment group")}
 // Keep unsupported OIDs from monopolizing the device's normal polling cycle.
 ctx,cancel:=context.WithTimeout(ctx,8*time.Second);defer cancel()
 p,e:=a.Reader.Walk(ctx,root);if e!=nil{return o,e}
 o.Metrics=extraMetrics(g,p);if len(o.Metrics)==0{return o,fmt.Errorf("no supported %s observations",g)}
 o.CollectedAt=time.Now().UTC();return o,nil
}
