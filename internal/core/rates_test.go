package core
import(
 "testing"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)
func sample(t time.Time,n uint64,disc uint64,bits string)model.Observation{
 l:=map[string]string{"if_index":"24","interface":"synthetic"}
 c:=map[string]string{"if_index":"24","interface":"synthetic","counter_bits":bits}
 speed:=uint64(100000000);up:=uint64(1);last:=uint64(1)
 return model.Observation{CollectedAt:t,Metrics:[]model.Metric{
 {Name:"interface_rx_bytes",Kind:model.Counter,Integer:&n,Labels:c},
 {Name:"interface_counter_discontinuity",Integer:&disc,Labels:l},
 {Name:"interface_last_change",Integer:&last,Labels:l},
 {Name:"interface_oper_status",Integer:&up,Labels:l},
 {Name:"interface_speed",Integer:&speed,Labels:l},
 }}
}
func TestRatePrecision(t *testing.T){now:=time.Now();a:=sample(now,9007199254740993,0,"64");b:=sample(now.Add(10*time.Second),9007199254741993,0,"64");o:=DeriveRates(a,b);if len(o.Metrics)!=6||*o.Metrics[5].Number!=800{t.Fatal(o)};if len(b.Metrics)!=5{t.Fatal("mutated input")}}
func TestRateReset(t *testing.T){now:=time.Now();a:=sample(now,1000,0,"64");b:=sample(now.Add(10*time.Second),2000,1,"64");if len(DeriveRates(a,b).Metrics)!=5{t.Fatal("discontinuity ignored")};b=sample(now.Add(10*time.Second),10,0,"64");if len(DeriveRates(a,b).Metrics)!=5{t.Fatal("reset ignored")}}
func TestCounter32Wrap(t *testing.T){now:=time.Now();a:=sample(now,4294967290,0,"32");b:=sample(now.Add(time.Second),4,0,"32");o:=DeriveRates(a,b);if len(o.Metrics)!=6||*o.Metrics[5].Number!=80{t.Fatal(o)}}

func TestPacketRates(t *testing.T){
 now:=time.Now()
 for _,name:=range []string{"interface_rx_unicast_packets","interface_tx_multicast_packets","interface_rx_broadcast_packets"}{
  a:=sample(now,100,0,"64");b:=sample(now.Add(10*time.Second),250,0,"64")
  a.Metrics[0].Name=name;b.Metrics[0].Name=name
  o:=DeriveRates(a,b);if len(o.Metrics)!=6||o.Metrics[5].Name!=name+"_rate"||*o.Metrics[5].Number!=15||o.Metrics[5].Unit!="packets_per_second"{t.Fatal(o)}
  b=sample(now.Add(10*time.Second),10,0,"64");b.Metrics[0].Name=name
  if len(DeriveRates(a,b).Metrics)!=5{t.Fatal("reset emitted packet rate")}
 }
}
