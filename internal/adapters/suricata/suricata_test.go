package suricata

import (
 "context"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)

func fixture(u,p,d int)string{
 return fmt.Sprintf("suricata_up 1\nsuricata_uptime_seconds %d\nsuricata_capture_kernel_packets_total{thread=\"W#1-demo\"} %de0\nsuricata_capture_kernel_drops_total{thread=\"W#1-demo\"} %d\nsuricata_decoder_bytes_total{thread=\"W#1-demo\"} %d\nsuricata_flow_active_flows{thread=\"W#1-demo\"} 123\nsuricata_flow_memuse_bytes 4096\nsuricata_detect_engine_rules_loaded{id=\"0\"} 10\n",u,p,d,p*100)
}
func snap(t *testing.T,at time.Time,u,p,d int)*snapshot{
 t.Helper();f,e:=parse(strings.NewReader(fixture(u,p,d)));if e!=nil{t.Fatal(e)};return &snapshot{at,float64(u),f}
}
func value(ms []model.Metric,n string)(float64,bool){for _,m:=range ms{if m.Name==n{return *m.Number,true}};return 0,false}
func TestRates(t *testing.T){
 now:=time.Now();a:=snap(t,now,100,1000,10);b:=snap(t,now.Add(15*time.Second),115,2500,25)
 ms:=normalize(a,b,"af_packet")
 for n,want:=range map[string]float64{"suricata_capture_packets_rate":100,"suricata_capture_drops_rate":1,"suricata_capture_drop_ratio":1,"suricata_throughput_bps":80000,"suricata_flow_memory":4096}{
  got,ok:=value(ms,n);if !ok||got!=want{t.Fatalf("%s: %v %v, want %v",n,got,ok,want)}
 }
 if _,ok:=value(ms,"suricata_flow_active_flows");ok{t.Fatal("unsafe active flows")}
 if _,ok:=value(normalize(a,b,""),"suricata_capture_drop_ratio");ok{t.Fatal("unknown capture mode")}
 for _,c:=range []*snapshot{snap(t,now.Add(15*time.Second),2,2500,25),snap(t,now.Add(15*time.Second),115,10,1),snap(t,now.Add(60*time.Second),160,2500,25)}{
  if _,ok:=value(normalize(a,c,"af_packet"),"suricata_capture_packets_rate");ok{t.Fatal("invalid interval/reset")}
 }
 if _,ok:=value(normalize(nil,b,"af_packet"),"suricata_capture_packets_rate");ok{t.Fatal("first sample")}
}
func TestMembershipAndRatio(t *testing.T){
 now:=time.Now();a:=snap(t,now,100,1000,10);b:=snap(t,now.Add(15*time.Second),115,2500,2000)
 if _,ok:=value(normalize(a,b,"af_packet"),"suricata_capture_drop_ratio");ok{t.Fatal("impossible ratio")}
 b.families["suricata_capture_kernel_packets_total"]["new"]=sample{map[string]string{"thread":"W#2-demo"},100}
 if _,ok:=value(normalize(a,b,"af_packet"),"suricata_capture_packets_rate");ok{t.Fatal("membership change")}
}
func TestParser(t *testing.T){
 for _,s:=range []string{"suricata_up NaN","suricata_up 1\nsuricata_up 1","suricata_capture_kernel_packets_total{thread=\"a\",thread=\"b\"} 1","suricata_up -1","suricata_up 1 extra",strings.Repeat("x",maxBody+1)}{if _,e:=parse(strings.NewReader(s));e==nil{t.Fatal("accepted invalid input")}}
}
func TestHTTP(t *testing.T){
 body:=fixture(100,1000,10)
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.Method!="GET"{t.Error("unexpected method")};fmt.Fprint(w,body)}));defer srv.Close()
 a,e:=New("sensor",srv.URL,"af_packet");if e!=nil{t.Fatal(e)};defer a.Close()
 if _,e=a.Collect(context.Background(),"sensor");e!=nil{t.Fatal(e)}
 body="suricata_up 0\n";if _,e=a.Collect(context.Background(),"sensor");e==nil||a.previous!=nil{t.Fatal("failed sample did not reset baseline")}
}
