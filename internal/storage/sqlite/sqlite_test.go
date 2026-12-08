package sqlite
import(
 "context"
 "path/filepath"
 "testing"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
 "github.com/ledthang/homelab-netmon/internal/storage"
)
func TestHistory(t *testing.T){s,e:=Open(filepath.Join(t.TempDir(),"history.db"));if e!=nil{t.Fatal(e)};defer s.Close();ctx:=context.Background();now:=time.Now().UTC().Truncate(time.Minute);v:=float64(42);o:=model.Observation{CollectedAt:now,Metrics:[]model.Metric{{Name:"interface_rx_rate",Kind:model.Gauge,Number:&v}}};for i:=0;i<2;i++{if e=s.Record(ctx,"synthetic","ports",o);e!=nil{t.Fatal(e)}};q:=storage.Query{Device:"synthetic",Metric:"interface_rx_rate",From:now,To:now.Add(time.Minute),Bucket:time.Minute};p,e:=s.Query(ctx,q);if e!=nil||len(p)!=1||p[0].Count!=1||p[0].Avg!=42{t.Fatalf("%+v %v",p,e)};if e=s.Prune(ctx,now.Add(time.Second));e!=nil{t.Fatal(e)};p,e=s.Query(ctx,q);if e!=nil||len(p)!=0{t.Fatalf("%+v %v",p,e)}}
