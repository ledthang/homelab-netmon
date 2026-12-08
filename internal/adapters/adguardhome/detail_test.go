package adguardhome
import("testing";"encoding/json";"strings";"github.com/ledthang/homelab-netmon/internal/model")
func TestDetails(t *testing.T){
 a:=makeDetail(stats{TopClients:[]map[string]uint64{{"client":10}},TopQueried:[]map[string]uint64{{"EXAMPLE.COM.":10}},TopBlocked:[]map[string]uint64{},UpstreamResponses:[]map[string]uint64{{"resolver":100}},UpstreamTimes:[]map[string]float64{{"resolver":0.01}}},24)
 b:=makeDetail(stats{TopClients:[]map[string]uint64{{"client":20}},TopQueried:[]map[string]uint64{{"example.com":20}},TopBlocked:[]map[string]uint64{},UpstreamResponses:[]map[string]uint64{{"resolver":300}},UpstreamTimes:[]map[string]float64{{"resolver":0.03}}},24)
 d:=mergeDetails([]*Detail{a,b},24,true)
 if !d.Complete||!d.Approximate||d.TopClients[0].Count!=30||d.TopQueried[0].Count!=30||d.Upstreams[0].AverageMS==nil||*d.Upstreams[0].AverageMS!=25{t.Fatalf("bad merge: %+v",d)}
 if mergeDetails([]*Detail{a},24,false).Complete{t.Fatal("partial detail marked complete")}
 raw,e:=json.Marshal(model.Observation{Detail:d});if e!=nil||strings.Contains(string(raw),"client"){t.Fatal("detail leaked into generic snapshot")}
}
