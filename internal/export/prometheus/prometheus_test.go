package prometheus
import(
 "bytes"
 "strings"
 "testing"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)
func TestFreshness(t *testing.T){
 now:=time.Now();n:=uint64(5);o:=model.Observation{CollectedAt:now,Metrics:[]model.Metric{{Name:"interface_rx_rate",Kind:model.Gauge,Integer:&n,Labels:map[string]string{"interface":"test\"port"}}}}
 d:=Device{Adapter:"generic",Groups:[]model.Group{{Name:"ports",Interval:15*time.Second}},States:map[string]model.GroupState{"ports":{Healthy:true,LastSuccess:now,Observation:&o}}}
 var b bytes.Buffer;Write(&b,map[string]Device{"synthetic":d},now);if !strings.Contains(b.String(),"netmon_interface_rx_rate")||!strings.Contains(b.String(),"test\\\"port"){t.Fatal(b.String())}
 b.Reset();Write(&b,map[string]Device{"synthetic":d},now.Add(time.Hour));if strings.Contains(b.String(),"netmon_interface_rx_rate")||!strings.Contains(b.String(),"} 0\n"){t.Fatal(b.String())}
}
