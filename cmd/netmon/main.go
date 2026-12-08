package main

import (
 "context"
 "encoding/json"
 "flag"
 "fmt"
 "io"
 "log"
 "net/http"
 "os"
 "os/signal"
 "strings"
 "sync"
 "strconv"
 "path/filepath"
 "github.com/ledthang/homelab-netmon/internal/export/prometheus"
 "github.com/ledthang/homelab-netmon/internal/storage"
 "github.com/ledthang/homelab-netmon/internal/storage/sqlite"
 "syscall"
 "time"
 "github.com/ledthang/homelab-netmon/internal/adapter"
 "github.com/ledthang/homelab-netmon/internal/adapters/generic"
 "github.com/ledthang/homelab-netmon/internal/adapters/cisco"
 "github.com/ledthang/homelab-netmon/internal/adapters/aruba"
 "github.com/ledthang/homelab-netmon/internal/adapters/mikrotik"
 "github.com/ledthang/homelab-netmon/internal/adapters/se109p"
 "github.com/ledthang/homelab-netmon/internal/adapters/adguardhome"
 "github.com/ledthang/homelab-netmon/internal/adapters/suricata"
 "github.com/ledthang/homelab-netmon/internal/core"
 "github.com/ledthang/homelab-netmon/internal/model"
 "github.com/ledthang/homelab-netmon/internal/transport/snmp"
)
var version="dev"
type device struct{ID,Adapter,Host,CommunityFile,Endpoint,Username,PasswordFile,CaptureMode string;WindowHours int;Port uint16; CiscoEnrichment, ArubaEnrichment, MikroTikEnrichment bool}
type clusterConfig struct{ID string;Members []string;WindowHours int}
type config struct{Clusters []clusterConfig;Listen string;Devices []device; HistoryPath string; RetentionDays int; DisableHistory bool}
func load(path string)(config,error){
 var c config;f,e:=os.Open(path);if e!=nil{return c,e};defer f.Close();b,e:=io.ReadAll(io.LimitReader(f,1048577));if e!=nil||len(b)>1048576{return c,fmt.Errorf("invalid config size")}
 d:=json.NewDecoder(strings.NewReader(string(b)));d.DisallowUnknownFields();if e=d.Decode(&c);e!=nil{return c,e};if d.Decode(new(any))!=io.EOF{return c,fmt.Errorf("trailing config data")};if c.Listen==""{c.Listen="127.0.0.1:9877"};if len(c.Devices)==0||len(c.Devices)>64{return c,fmt.Errorf("expected 1–64 devices")};if c.HistoryPath==""{c.HistoryPath="/var/lib/netmon/history.db"};if c.RetentionDays==0{c.RetentionDays=7};if c.RetentionDays<1||c.RetentionDays>90{return c,fmt.Errorf("retention must be 1–90 days")};return c,nil
}
func open(d device)(adapter.Adapter,error){
 var r core.Registry
 for _,name:=range []string{"generic","mikrotik","cisco","aruba"}{n:=name;_ = r.Register(n,func()(adapter.Adapter,error){if d.Host==""||d.CommunityFile==""{return nil,fmt.Errorf("host and community file required")};b,e:=os.ReadFile(d.CommunityFile);if e!=nil{return nil,fmt.Errorf("cannot read community file")};secret:=strings.TrimRight(string(b),"\r\n");if secret==""{return nil,fmt.Errorf("empty community")};a:=&generic.Adapter{ID:d.ID,Reader:snmp.Client{Host:d.Host,Port:d.Port,Community:secret}};switch n{case "mikrotik":return &mikrotik.Adapter{Adapter:a,Enrichment:d.MikroTikEnrichment},nil;case "cisco":return &cisco.Adapter{Adapter:a,Enrichment:d.CiscoEnrichment},nil;case "aruba":return &aruba.Adapter{Adapter:a,Enrichment:d.ArubaEnrichment},nil};return a,nil})}
 _=r.Register("se109p",func()(adapter.Adapter,error){if d.Endpoint==""{return nil,fmt.Errorf("endpoint required")};return &se109p.Adapter{ID:d.ID,Endpoint:d.Endpoint},nil})
 _=r.Register("adguardhome",func()(adapter.Adapter,error){b,e:=os.ReadFile(d.PasswordFile);if e!=nil{return nil,fmt.Errorf("cannot read AGH password file")};return adguardhome.New(d.ID,d.Endpoint,d.Username,strings.TrimRight(string(b),"\r\n"),d.WindowHours)})
 _=r.Register("suricata",func()(adapter.Adapter,error){return suricata.New(d.ID,d.Endpoint,d.CaptureMode)})
 return r.Open(d.Adapter)
}
type state struct{Adapter string;Cache *core.Cache;A adapter.Adapter}
func main(){
 p:=flag.String("config","config.json","configuration file");v:=flag.Bool("version",false,"print version");flag.Parse();if *v{fmt.Println(version);return}
 cfg,e:=load(*p);if e!=nil{log.Fatal(e)};states:=map[string]state{}
 for _,d:=range cfg.Devices{if d.ID==""{log.Fatal("device ID required")};if _,ok:=states[d.ID];ok{log.Fatal("duplicate device ID")};a,e:=open(d);if e!=nil{log.Fatal(e)};states[d.ID]=state{d.Adapter,&core.Cache{},a}}
 triggers:=make(map[string]chan struct{});memberTriggers:=make(map[string][]chan struct{});
 if len(cfg.Clusters)>16{log.Fatal("too many clusters")}
 for _,c:=range cfg.Clusters{
  if c.ID==""||len(c.Members)==0{log.Fatal("cluster ID and members required")};if _,ok:=states[c.ID];ok{log.Fatal("duplicate cluster ID")}
  if c.WindowHours==0{c.WindowHours=24};if c.WindowHours<1||c.WindowHours>2160{log.Fatal("invalid cluster window")}
  cluster:=&adguardhome.Cluster{ID:c.ID,WindowHours:c.WindowHours};seen:=map[string]bool{}
  for _,id:=range c.Members{s,ok:=states[id];if !ok||s.Adapter!="adguardhome"||seen[id]{log.Fatal("invalid AGH cluster member")};seen[id]=true;if s.A.(*adguardhome.Adapter).WindowHours!=c.WindowHours{log.Fatal("AGH cluster window mismatch")};cluster.Members=append(cluster.Members,adguardhome.Member{ID:id,Snapshot:s.Cache.Snapshot})}
  ch:=make(chan struct{},1);triggers[c.ID]=ch;for _,id:=range c.Members{memberTriggers[id]=append(memberTriggers[id],ch)}
  states[c.ID]=state{"adguardhome_cluster",&core.Cache{},cluster}
 }
 for id,chs:=range memberTriggers{channels:=chs;states[id].Cache.OnUpdate=func(){for _,ch:=range channels{select{case ch<-struct{}{}:default:}}}}
 var history storage.Store
 if !cfg.DisableHistory{if e=os.MkdirAll(filepath.Dir(cfg.HistoryPath),0700);e!=nil{log.Fatal("cannot create history directory")};history,e=sqlite.Open(cfg.HistoryPath);if e!=nil{log.Fatal("cannot open history database: ",e)};defer history.Close()}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop();slots:=make(chan struct{},3);var wg sync.WaitGroup
 for id,s:=range states{wg.Add(1);go func(id string,s state){defer wg.Done();defer s.A.Close();sink:=func(group string,o model.Observation){if history==nil{return};hctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel();if e:=history.Record(hctx,id,group,o);e!=nil&&ctx.Err()==nil{log.Printf("history write failed: %v",e)}};if ch,ok:=triggers[id];ok{core.RunTriggered(ctx,s.A,s.Cache,ch,sink);return};if e:=core.Run(ctx,s.A,s.Cache,slots,45*time.Second,sink);e!=nil&&ctx.Err()==nil{log.Printf("collector stopped: %v",e)}}(id,s)}
 if history!=nil{wg.Add(1);go func(){defer wg.Done();ticker:=time.NewTicker(15*time.Minute);defer ticker.Stop();for{pctx,cancel:=context.WithTimeout(ctx,30*time.Second);e:=history.Prune(pctx,time.Now().Add(-time.Duration(cfg.RetentionDays)*24*time.Hour));cancel();if e!=nil&&ctx.Err()==nil{log.Printf("history prune failed: %v",e)};select{case <-ctx.Done():return;case <-ticker.C:}}}()}
 mux:=http.NewServeMux();mux.HandleFunc("/api/v1/snapshot",func(w http.ResponseWriter,r *http.Request){if r.Method!=http.MethodGet{w.WriteHeader(405);return};type item struct{Adapter string;Groups map[string]model.GroupState;GroupIntervalsSeconds map[string]float64};out:=map[string]item{};for k,s:=range states{intervals:=map[string]float64{};for _,g:=range s.A.Groups(){intervals[g.Name]=g.Interval.Seconds()};out[k]=item{s.Adapter,s.Cache.Snapshot(),intervals}};w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(out)})
 mux.HandleFunc("/api/v1/dns",func(w http.ResponseWriter,r *http.Request){
  if r.Method!=http.MethodGet{w.WriteHeader(405);return}
  id:=r.URL.Query().Get("device");s,ok:=states[id];if !ok||(s.Adapter!="adguardhome"&&s.Adapter!="adguardhome_cluster"){http.Error(w,"unknown DNS device",404);return}
  g:=s.Cache.Snapshot()["dns"];if !g.Healthy||g.Observation==nil||time.Since(g.LastSuccess)>adguardhome.Freshness{http.Error(w,"DNS statistics unavailable",503);return}
  detail,ok:=g.Observation.Detail.(*adguardhome.Detail);if !ok{http.Error(w,"DNS details unavailable",503);return}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");_ = json.NewEncoder(w).Encode(struct{Device string;CollectedAt time.Time;Detail *adguardhome.Detail}{id,g.Observation.CollectedAt,detail})
 })
 mux.HandleFunc("/healthz",func(w http.ResponseWriter,r *http.Request){for _,s:=range states{g:=s.Cache.Snapshot();for _,expected:=range s.A.Groups(){if expected.Optional{continue};v,ok:=g[expected.Name];if !ok||!v.Healthy||time.Since(v.LastSuccess)>2*expected.Interval+45*time.Second{http.Error(w,"not ready",503);return}}};fmt.Fprintln(w,"ok")})
 mux.HandleFunc("/api/v1/history",func(w http.ResponseWriter,r *http.Request){if r.Method!=http.MethodGet{w.WriteHeader(405);return};if history==nil{http.Error(w,"history disabled",503);return};v:=r.URL.Query();hours,e:=strconv.Atoi(v.Get("hours"));if e!=nil||hours<1||hours>24*cfg.RetentionDays{http.Error(w,"invalid hours",400);return};bucket,e:=strconv.Atoi(v.Get("bucket"));if e!=nil||bucket<1||bucket>86400||int64(hours)*3600/int64(bucket)>2000{http.Error(w,"invalid bucket",400);return};labels:=map[string]string{};if raw:=v.Get("labels");raw!=""{if len(raw)>2048||json.Unmarshal([]byte(raw),&labels)!=nil{http.Error(w,"invalid labels",400);return}};if _,ok:=states[v.Get("device")];!ok||v.Get("metric")==""{http.Error(w,"invalid device or metric",400);return};now:=time.Now().UTC();q:=storage.Query{Device:v.Get("device"),Metric:v.Get("metric"),Labels:labels,From:now.Add(-time.Duration(hours)*time.Hour),To:now,Bucket:time.Duration(bucket)*time.Second};qctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel();points,e:=history.Query(qctx,q);if e!=nil{http.Error(w,"history query failed",503);return};w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(points)})
 mux.HandleFunc("/metrics",func(w http.ResponseWriter,r *http.Request){if r.Method!=http.MethodGet{w.WriteHeader(405);return};d:=map[string]prometheus.Device{};for id,s:=range states{d[id]=prometheus.Device{Adapter:s.Adapter,Groups:s.A.Groups(),States:s.Cache.Snapshot()}};w.Header().Set("Content-Type","text/plain; version=0.0.4; charset=utf-8");prometheus.Write(w,d,time.Now())})
 server:=&http.Server{Addr:cfg.Listen,Handler:mux,ReadHeaderTimeout:5*time.Second,WriteTimeout:10*time.Second,IdleTimeout:30*time.Second}
 go func(){<-ctx.Done();c,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();_ = server.Shutdown(c)}()
 if e=server.ListenAndServe();e!=nil&&e!=http.ErrServerClosed{log.Print(e)};stop();wg.Wait()
}
