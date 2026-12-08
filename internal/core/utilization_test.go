package core
import(
 "testing"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)
func TestUtilization(t *testing.T){
 now:=time.Now();a:=sample(now,1000,0,"64");b:=sample(now.Add(time.Second),1251000,0,"64")
 o:=DeriveUtilization(DeriveRates(a,b))
 if len(o.Metrics)!=7||o.Metrics[6].Name!="interface_rx_utilization"||*o.Metrics[6].Number!=10{t.Fatal(o)}
 down:=uint64(2);o.Metrics[3].Integer=&down
 if len(DeriveUtilization(o).Metrics)!=7{t.Fatal("down interface produced utilization")}
}
func TestPacketRate(t *testing.T){
 now:=time.Now();a:=sample(now,1000,0,"32");b:=sample(now.Add(10*time.Second),1030,0,"32")
 a.Metrics[0].Name="interface_rx_errors";b.Metrics[0].Name="interface_rx_errors"
 o:=DeriveRates(a,b)
 if len(o.Metrics)!=6||o.Metrics[5].Name!="interface_rx_errors_rate"||o.Metrics[5].Unit!="packets_per_second"||*o.Metrics[5].Number!=3{t.Fatal(o)}
 reset:=uint64(1);b.Metrics[0].Integer=&reset
 if len(DeriveRates(a,b).Metrics)!=5{t.Fatal("packet reset inferred as wrap")}
}
func TestNativeIntegerRate(t *testing.T){
 o:=sample(time.Now(),0,0,"64");rate:=uint64(25000000)
 o.Metrics=append(o.Metrics,model.Metric{Name:"interface_tx_rate",Kind:model.Gauge,Integer:&rate,Labels:o.Metrics[4].Labels})
 r:=DeriveUtilization(o)
 if len(r.Metrics)!=7||*r.Metrics[6].Number!=25{t.Fatal(r)}
}
