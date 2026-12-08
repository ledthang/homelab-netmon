package adguardhome
import("context";"fmt";"net/http";"net/http/httptest";"testing";"time";"github.com/ledthang/homelab-netmon/internal/model")
func TestCollect(t *testing.T){
 srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  u,p,ok:=r.BasicAuth();if !ok||u!="test"||p!="secret"||r.Method!="GET"{t.Error("unexpected request");w.WriteHeader(401);return}
  switch r.URL.Path{case "/control/status":fmt.Fprint(w,`{"running":true,"protection_enabled":true}`);case "/control/stats/config":fmt.Fprint(w,`{"enabled":true,"interval":86400000}`);case "/control/stats":if r.URL.Query().Get("recent")!="3600000"{t.Error("wrong window")};fmt.Fprint(w,`{"time_units":"hours","dns_queries":[100],"num_dns_queries":100,"num_blocked_filtering":20,"avg_processing_time":0.05}`);default:w.WriteHeader(404)}
 }));defer srv.Close()
 a,e:=New("a",srv.URL,"test","secret",1);if e!=nil{t.Fatal(e)};a.client=srv.Client()
 o,e:=a.Collect(context.Background(),"dns");if e!=nil{t.Fatal(e)};if x,_:=number(&o,"dns_avg_processing_ms");x!=50{t.Fatal(x)};if x,_:=number(&o,"dns_block_ratio");x!=20{t.Fatal(x)}
}
func TestCluster(t *testing.T){
 makeMember:=func(q,b uint64,lat float64,healthy bool)Member{return Member{Snapshot:func()map[string]model.GroupState{now:=time.Now().Add(-time.Second);return map[string]model.GroupState{"status":{Healthy:true,LastSuccess:now,Observation:&model.Observation{Metrics:[]model.Metric{gauge("dns_running","state",1)}}},"dns":{Healthy:healthy,LastSuccess:now,Observation:&model.Observation{Metrics:[]model.Metric{gauge("dns_window_seconds","seconds",86400),gauge("dns_queries","queries",q),gauge("dns_blocked_filtering","queries",b),real("dns_avg_processing_ms","milliseconds",lat)}}}}}}}
 c:=Cluster{WindowHours:24,Members:[]Member{makeMember(100,20,10,true),makeMember(300,60,30,true)}}
 o,e:=c.Collect(context.Background(),"dns");if e!=nil{t.Fatal(e)};if q,_:=integer(&o,"dns_queries");q!=400{t.Fatal(q)};if x,_:=number(&o,"dns_avg_processing_ms");x!=25{t.Fatal(x)}
 c.Members[1]=makeMember(300,60,30,false);o,e=c.Collect(context.Background(),"dns");if e!=nil{t.Fatal(e)};if _,ok:=integer(&o,"dns_queries");ok{t.Fatal("partial total")};if x,_:=integer(&o,"dns_nodes_covered");x!=1{t.Fatal(x)}
}
