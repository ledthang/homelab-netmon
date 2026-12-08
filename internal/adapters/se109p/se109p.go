package se109p

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)

type Adapter struct { ID, Endpoint string; Client *http.Client; rates packetTracker }
type status struct { Healthy bool; LastSuccess time.Time }
type snapshot struct {
 UptimeSeconds uint64
 Packets struct { Pkts []uint64 }
 Details []struct { RX, TX []uint64 }
 PVID struct { Pvids []uint64 }
 VLAN struct { Vids, TagMbrs, UntagMbrs []uint64 }
 Ports struct { State, Spd_act, Rx_rate, Tx_rate []uint64 }
 PoEBudget struct { System_power_limit, System_power_consumption, System_power_remain uint64 }
 PoE struct { State, Power, Current, Voltage, Powerstatus []uint64 }
}
type envelope struct { Snapshot *snapshot; Groups map[string]status }
func(a *Adapter) Close()error{return nil}
func(a *Adapter) Discover(context.Context)(model.DeviceInfo,error){return model.DeviceInfo{ID:a.ID,Adapter:"se109p",Description:"SE109P Pro exporter"},nil}
func(a *Adapter) Groups()[]model.Group{return []model.Group{{Name:"ports",Interval:15*time.Second},{Name:"poe",Interval:30*time.Second},{Name:"details",Interval:60*time.Second},{Name:"config",Interval:300*time.Second}}}
func(a *Adapter) fetch(ctx context.Context)(envelope,error){
 var v envelope
 u,e:=url.Parse(a.Endpoint);if e!=nil||u.Host==""||u.User!=nil||(u.Scheme!="http"&&u.Scheme!="https"){return v,fmt.Errorf("invalid exporter endpoint")}
 h:=a.Client;if h==nil{h=&http.Client{Timeout:5*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil);if e!=nil{return v,fmt.Errorf("invalid request")}
 res,e:=h.Do(req);if e!=nil{return v,fmt.Errorf("exporter unavailable")};defer res.Body.Close()
 if res.StatusCode!=200&&res.StatusCode!=503{return v,fmt.Errorf("exporter HTTP %d",res.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(res.Body,1048577));if e!=nil||len(b)>1048576{return v,fmt.Errorf("invalid response size")}
 if e=json.Unmarshal(b,&v);e!=nil||v.Snapshot==nil{return v,fmt.Errorf("invalid snapshot")};return v,nil
}
func(a *Adapter) Collect(ctx context.Context,group string)(result model.Observation, err error){
 defer func(){if err!=nil{a.rates.invalidate(group)}}()
 var o model.Observation
 v,e:=a.fetch(ctx);if e!=nil{return o,e};g,ok:=v.Groups[group];if !ok||!g.Healthy||g.LastSuccess.IsZero()||time.Since(g.LastSuccess)>maxAge(group)||g.LastSuccess.After(time.Now().Add(10*time.Second)){return o,fmt.Errorf("upstream group unhealthy or stale")}
 o.CollectedAt=g.LastSuccess;s:=v.Snapshot
 add:=func(n,u string,x uint64,l map[string]string){o.Metrics=append(o.Metrics,model.Metric{Name:n,Unit:u,Kind:model.Gauge,Integer:&x,Labels:l})}
 real:=func(n,u string,x float64,l map[string]string){o.Metrics=append(o.Metrics,model.Metric{Name:n,Unit:u,Kind:model.Gauge,Number:&x,Labels:l})}
 switch group{
 case "ports":
  p:=s.Ports;if len(p.State)<9||len(p.Spd_act)<9||len(p.Rx_rate)<9||len(p.Tx_rate)<9{return o,fmt.Errorf("short ports arrays")}
  add("uptime","centiseconds",s.UptimeSeconds*100,nil)
  if len(s.Packets.Pkts)<36{return o,fmt.Errorf("short basic counters")};for i:=0;i<9;i++{l:=map[string]string{"if_index":fmt.Sprint(i+1),"interface":fmt.Sprintf("port%d",i+1)};for j,n:=range []string{"tx_good","tx_failed","rx_good","rx_failed"}{add("interface_"+n+"_packets_raw","packets",s.Packets.Pkts[4*i+j],l)}}
  speeds:=[]uint64{0,0,10,10,100,100,1000,2500,10000}
  for i:=0;i<9;i++{l:=map[string]string{"if_index":fmt.Sprint(i+1),"interface":fmt.Sprintf("port%d",i+1)};admin:=uint64(2);if p.State[i]!=0{admin=1};add("interface_admin_status","",admin,l);sp:=p.Spd_act[i];if sp==1||sp>=9{continue};oper:=uint64(2);rx,tx:=uint64(0),uint64(0);if admin==1&&sp>=2{oper=1;rx=p.Rx_rate[i]*1000;tx=p.Tx_rate[i]*1000;add("interface_speed","bits_per_second",speeds[sp]*1000000,l)};add("interface_oper_status","",oper,l);add("interface_rx_rate","bits_per_second",rx,l);add("interface_tx_rate","bits_per_second",tx,l)}
 case "details":
  if len(s.Details)<9{return o,fmt.Errorf("short detail array")};for i,d:=range s.Details[:9]{if len(d.RX)<10||len(d.TX)<10{return o,fmt.Errorf("short detail counters")};l:=map[string]string{"if_index":fmt.Sprint(i+1),"interface":fmt.Sprintf("port%d",i+1)};for j,n:=range []string{"unicast","multicast","broadcast","pause","undersize","oversize","crc","fragments","jabbers","collisions"}{add("interface_rx_"+n+"_packets_raw","packets",d.RX[j],l);add("interface_tx_"+n+"_packets_raw","packets",d.TX[j],l)}}
 case "config":
  if len(s.PVID.Pvids)<9{return o,fmt.Errorf("short PVID array")};for i,v:=range s.PVID.Pvids[:9]{add("interface_pvid","",v,map[string]string{"if_index":fmt.Sprint(i+1),"interface":fmt.Sprintf("port%d",i+1)})};for j,v:=range s.VLAN.Vids{if v==0||v>4094{continue};if j>=len(s.VLAN.TagMbrs)||j>=len(s.VLAN.UntagMbrs){return o,fmt.Errorf("short VLAN masks")};for i:=0;i<9;i++{for _,m:=range []struct{mask uint64;mode string}{{s.VLAN.TagMbrs[j],"tagged"},{s.VLAN.UntagMbrs[j],"untagged"}}{if m.mask&(1<<i)!=0{add("vlan_port_member","",1,map[string]string{"if_index":fmt.Sprint(i+1),"interface":fmt.Sprintf("port%d",i+1),"vlan":fmt.Sprint(v),"mode":m.mode})}}}}
 case "poe":
  p:=s.PoE;if len(p.Power)<8||len(p.Voltage)<8||len(p.Current)<8||len(p.Powerstatus)<8||len(p.State)<8{return o,fmt.Errorf("short PoE arrays")}
  real("poe_budget","watts",float64(s.PoEBudget.System_power_limit)/10,nil);real("poe_consumption","watts",float64(s.PoEBudget.System_power_consumption)/10,nil)
  for i:=0;i<8;i++{l:=map[string]string{"if_index":fmt.Sprint(i+1),"interface":fmt.Sprintf("port%d",i+1)};real("poe_power","watts",float64(p.Power[i])/10,l);if p.Voltage[i]>0{real("poe_voltage","volts",float64(p.Voltage[i])/10,l)};if p.Current[i]>0{real("poe_current","amperes",float64(p.Current[i])/1000,l)};add("poe_status","",p.Powerstatus[i],l)}
 default:return o,fmt.Errorf("unknown group")
 };if group=="ports"||group=="details"{a.rates.apply(group,v,&o)};return o,nil
}

func maxAge(g string)time.Duration{if g=="config"{return 11*time.Minute};if g=="details"{return 3*time.Minute};return 2*time.Minute}
