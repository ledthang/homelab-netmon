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
 "syscall"
 "time"
 "github.com/ledthang/homelab-netmon/internal/adapter"
 "github.com/ledthang/homelab-netmon/internal/adapters/generic"
 "github.com/ledthang/homelab-netmon/internal/adapters/cisco"
 "github.com/ledthang/homelab-netmon/internal/adapters/aruba"
 "github.com/ledthang/homelab-netmon/internal/adapters/mikrotik"
 "github.com/ledthang/homelab-netmon/internal/adapters/se109p"
 "github.com/ledthang/homelab-netmon/internal/core"
 "github.com/ledthang/homelab-netmon/internal/model"
 "github.com/ledthang/homelab-netmon/internal/transport/snmp"
)
var version="dev"
type device struct{ID,Adapter,Host,CommunityFile,Endpoint string;Port uint16}
type config struct{Listen string;Devices []device}
func load(path string)(config,error){
 var c config;f,e:=os.Open(path);if e!=nil{return c,e};defer f.Close();b,e:=io.ReadAll(io.LimitReader(f,1048577));if e!=nil||len(b)>1048576{return c,fmt.Errorf("invalid config size")}
 d:=json.NewDecoder(strings.NewReader(string(b)));d.DisallowUnknownFields();if e=d.Decode(&c);e!=nil{return c,e};if d.Decode(new(any))!=io.EOF{return c,fmt.Errorf("trailing config data")};if c.Listen==""{c.Listen="127.0.0.1:9877"};if len(c.Devices)==0||len(c.Devices)>64{return c,fmt.Errorf("expected 1–64 devices")};return c,nil
}
func open(d device)(adapter.Adapter,error){
 var r core.Registry
 for _,name:=range []string{"generic","mikrotik","cisco","aruba"}{n:=name;_ = r.Register(n,func()(adapter.Adapter,error){if d.Host==""||d.CommunityFile==""{return nil,fmt.Errorf("host and community file required")};b,e:=os.ReadFile(d.CommunityFile);if e!=nil{return nil,fmt.Errorf("cannot read community file")};secret:=strings.TrimRight(string(b),"\r\n");if secret==""{return nil,fmt.Errorf("empty community")};a:=&generic.Adapter{ID:d.ID,Reader:snmp.Client{Host:d.Host,Port:d.Port,Community:secret}};switch n{case "mikrotik":return &mikrotik.Adapter{Adapter:a},nil;case "cisco":return &cisco.Adapter{Adapter:a},nil;case "aruba":return &aruba.Adapter{Adapter:a},nil};return a,nil})}
 _=r.Register("se109p",func()(adapter.Adapter,error){if d.Endpoint==""{return nil,fmt.Errorf("endpoint required")};return &se109p.Adapter{ID:d.ID,Endpoint:d.Endpoint},nil})
 return r.Open(d.Adapter)
}
type state struct{Adapter string;Cache *core.Cache;A adapter.Adapter}
func main(){
 p:=flag.String("config","config.json","configuration file");v:=flag.Bool("version",false,"print version");flag.Parse();if *v{fmt.Println(version);return}
 cfg,e:=load(*p);if e!=nil{log.Fatal(e)};states:=map[string]state{}
 for _,d:=range cfg.Devices{if d.ID==""{log.Fatal("device ID required")};if _,ok:=states[d.ID];ok{log.Fatal("duplicate device ID")};a,e:=open(d);if e!=nil{log.Fatal(e)};states[d.ID]=state{d.Adapter,&core.Cache{},a}}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop();slots:=make(chan struct{},3);var wg sync.WaitGroup
 for _,s:=range states{wg.Add(1);go func(s state){defer wg.Done();defer s.A.Close();_ = core.Run(ctx,s.A,s.Cache,slots,45*time.Second)}(s)}
 mux:=http.NewServeMux();mux.HandleFunc("/api/v1/snapshot",func(w http.ResponseWriter,r *http.Request){if r.Method!=http.MethodGet{w.WriteHeader(405);return};type item struct{Adapter string;Groups map[string]model.GroupState};out:=map[string]item{};for k,s:=range states{out[k]=item{s.Adapter,s.Cache.Snapshot()}};w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(out)})
 mux.HandleFunc("/healthz",func(w http.ResponseWriter,r *http.Request){for _,s:=range states{g:=s.Cache.Snapshot();for _,expected:=range s.A.Groups(){v,ok:=g[expected.Name];if !ok||!v.Healthy||time.Since(v.LastSuccess)>2*expected.Interval+45*time.Second{http.Error(w,"not ready",503);return}}};fmt.Fprintln(w,"ok")})
 server:=&http.Server{Addr:cfg.Listen,Handler:mux,ReadHeaderTimeout:5*time.Second,WriteTimeout:10*time.Second,IdleTimeout:30*time.Second}
 go func(){<-ctx.Done();c,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();_ = server.Shutdown(c)}()
 if e=server.ListenAndServe();e!=nil&&e!=http.ErrServerClosed{log.Print(e)};stop();wg.Wait()
}
