package se109p
import("testing";"time";"github.com/ledthang/homelab-netmon/internal/model")
func TestPacketTracker(t *testing.T){
 now:=time.Now();p:=packetTracker{};s:=&snapshot{UptimeSeconds:100}
 s.Ports.State=make([]uint64,9);s.Ports.Spd_act=make([]uint64,9);s.Ports.State[0]=1;s.Ports.Spd_act[0]=7
 v:=envelope{Snapshot:s,Groups:map[string]status{}}
 sample:=func(group string,at time.Time,n uint64)model.Observation{
  v.Groups["ports"]=status{Healthy:true,LastSuccess:at}
  o:=model.Observation{CollectedAt:at,Metrics:[]model.Metric{{Name:"interface_rx_unicast_packets_raw",Kind:model.Gauge,Integer:&n,Labels:map[string]string{"if_index":"1","interface":"port1"}}}}
  p.apply(group,v,&o);return o
 }
 a:=sample("details",now.Add(-30*time.Second),100);if len(a.Metrics)!=1{t.Fatal(a)}
 b:=sample("details",now.Add(-15*time.Second),250);if len(b.Metrics)!=2||*b.Metrics[1].Number!=10{t.Fatal(b)}
 b=sample("details",now.Add(-15*time.Second),250);if len(b.Metrics)!=2||*b.Metrics[1].Number!=10{t.Fatal("duplicate lost rate")}
 b=sample("details",now.Add(-10*time.Second),1);if len(b.Metrics)!=1{t.Fatal("wrap inferred")}
 s.Ports.Spd_act[0]=6;b=sample("details",now.Add(-5*time.Second),100);if len(b.Metrics)!=1{t.Fatal("link change")}
 s.UptimeSeconds=1;b=sample("details",now,200);if len(b.Metrics)!=1{t.Fatal("reboot")}
 p.invalidate("details");b=sample("details",now.Add(time.Second),300);if len(b.Metrics)!=1{t.Fatal("failure")}
}
