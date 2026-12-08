// Package suricata consumes the Corelight Suricata exporter, not the command socket.
package suricata

import (
 "bufio"
 "context"
 "fmt"
 "io"
 "math"
 "net/http"
 "net/url"
 "regexp"
 "sort"
 "strconv"
 "strings"
 "time"

 "github.com/ledthang/homelab-netmon/internal/model"
)

const Interval = 15*time.Second
const maxBody = 2*1024*1024
type sample struct { labels map[string]string; value float64 }
type snapshot struct { at time.Time; uptime float64; families map[string]map[string]sample }
type Adapter struct { ID, Endpoint, CaptureMode string; client *http.Client; previous *snapshot }
type counterSpec struct { source, name, unit string; workers bool }
var counters = []counterSpec{
 {"suricata_capture_kernel_packets_total","suricata_capture_packets_rate","packets/s",true},
 {"suricata_capture_kernel_drops_total","suricata_capture_drops_rate","packets/s",true},
 {"suricata_decoder_bytes_total","suricata_throughput_bps","bits/s",true},
 {"suricata_decoder_packets_total","suricata_decoded_packets_rate","packets/s",true},
 {"suricata_capture_errors_total","suricata_capture_errors_rate","errors/s",true},
 {"suricata_detect_alerts_total","suricata_alerts_rate","alerts/s",false},
 {"suricata_detect_alerts_suppressed_total","suricata_suppressed_alerts_rate","alerts/s",false},
 {"suricata_detect_alert_queue_overflows_total","suricata_alert_overflow_rate","events/s",false},
 {"suricata_flow_all_total","suricata_new_flows_rate","flows/s",false},
 {"suricata_tcp_reassembly_gap_total","suricata_reassembly_gaps_rate","events/s",false},
 {"suricata_tcp_ssn_memcap_drop_total","suricata_tcp_session_memcap_drops_rate","events/s",false},
 {"suricata_tcp_segment_memcap_drop_total","suricata_tcp_segment_memcap_drops_rate","events/s",false},
 {"suricata_flow_emerg_mode_entered_total","suricata_emergency_events_rate","events/s",false},
 {"suricata_app_layer_flows_total","suricata_protocol_flows_rate","flows/s",false},
}
type gaugeSpec struct { source,name,unit,label string }
var gauges = []gaugeSpec{
 {"suricata_uptime_seconds","suricata_uptime","seconds",""},
 {"suricata_flow_memuse_bytes","suricata_flow_memory","bytes",""},
 {"suricata_tcp_memuse_bytes","suricata_tcp_memory","bytes",""},
 {"suricata_tcp_reassembly_memuse_bytes","suricata_reassembly_memory","bytes",""},
 {"suricata_detect_engine_rules_loaded","suricata_rules_loaded","rules","id"},
 {"suricata_detect_engine_rules_failed","suricata_rules_failed","rules","id"},
}
var allowed = func() map[string]bool { m:=map[string]bool{"suricata_up":true}; for _,s:=range counters{m[s.source]=true};for _,s:=range gauges{m[s.source]=true};return m }()
var lineRE=regexp.MustCompile(`^([a-zA-Z_:][a-zA-Z0-9_:]*)(?:\{(.*)\})?[ \t]+([^ \t]+)[ \t]*$`)
var labelRE=regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*)="((?:[^"\\]|\\["\\n])*)"`)
func New(id,endpoint,mode string)(*Adapter,error){
 u,e:=url.Parse(endpoint)
 if e!=nil||u.Host==""||(u.Scheme!="http"&&u.Scheme!="https")||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Opaque!=""{return nil,fmt.Errorf("invalid Suricata metrics URL")}
 if mode!=""&&mode!="af_packet"{return nil,fmt.Errorf("unsupported Suricata capture mode")}
 return &Adapter{ID:id,Endpoint:endpoint,CaptureMode:mode,client:&http.Client{Timeout:10*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}},nil
}
func(a *Adapter) Discover(context.Context)(model.DeviceInfo,error){return model.DeviceInfo{ID:a.ID,Adapter:"suricata",Description:"Suricata exporter"},nil}
func(a *Adapter) Groups()[]model.Group{return []model.Group{{Name:"sensor",Interval:Interval}}}
func(a *Adapter) Close()error{a.client.CloseIdleConnections();return nil}
func parseLabels(raw string)(map[string]string,string,error){
 labels:=map[string]string{};keys:=[]string{}
 for raw!=""{
  p:=labelRE.FindStringSubmatch(raw);if p==nil{return nil,"",fmt.Errorf("invalid label")}
  if _,ok:=labels[p[1]];ok{return nil,"",fmt.Errorf("duplicate label")}
  v,e:=strconv.Unquote("\""+p[2]+"\"");if e!=nil||len(v)>128{return nil,"",fmt.Errorf("invalid label value")}
  labels[p[1]]=v;keys=append(keys,p[1]);raw=raw[len(p[0]):]
  if raw==""{break};if raw[0]!=','{return nil,"",fmt.Errorf("invalid label separator")};raw=raw[1:];if raw==""{return nil,"",fmt.Errorf("trailing separator")}
 }
 sort.Strings(keys);var key strings.Builder;for _,k:=range keys{key.WriteString(k);key.WriteString("=");key.WriteString(strconv.Quote(labels[k]));key.WriteByte(',')}
 return labels,key.String(),nil
}
func parse(r io.Reader)(map[string]map[string]sample,error){
 b,e:=io.ReadAll(io.LimitReader(r,maxBody+1));if e!=nil||len(b)>maxBody{return nil,fmt.Errorf("invalid Suricata response size")}
 out:=map[string]map[string]sample{};scanner:=bufio.NewScanner(strings.NewReader(string(b)));scanner.Buffer(make([]byte,4096),65536);count:=0
 for scanner.Scan(){
  l:=strings.TrimSpace(scanner.Text());if l==""||strings.HasPrefix(l,"#"){continue}
  end:=strings.IndexAny(l,"{ \t");if end<0{continue};if !allowed[l[:end]]{continue}
  p:=lineRE.FindStringSubmatch(l);if p==nil{return nil,fmt.Errorf("invalid Suricata sample")}
  labels,key,e:=parseLabels(p[2]);if e!=nil{return nil,e}
  v,e:=strconv.ParseFloat(p[3],64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0)||v<0{return nil,fmt.Errorf("invalid Suricata value")}
  if out[p[1]]==nil{out[p[1]]=map[string]sample{}}
  if _,ok:=out[p[1]][key];ok{return nil,fmt.Errorf("duplicate Suricata sample")}
  count++;if count>4096{return nil,fmt.Errorf("too many Suricata samples")}
  out[p[1]][key]=sample{labels,v}
 }
 if e:=scanner.Err();e!=nil{return nil,e};return out,nil
}
func single(f map[string]map[string]sample,n string)(float64,bool){s,ok:=f[n][""];return s.value,ok&&len(f[n])==1}
func metric(n,u string,v float64,l map[string]string)model.Metric{return model.Metric{Name:n,Unit:u,Kind:model.Gauge,Number:&v,Labels:l}}
func captureThread(t string)bool{return t=="Total"||strings.HasPrefix(t,"W#")||strings.HasPrefix(t,"W-")||strings.HasPrefix(t,"RX")}
func validCounter(s sample,app bool)bool{
 t:=s.labels["thread"];if t==""{return false}
 if app{return len(s.labels)==2&&s.labels["app"]!=""&&captureThread(t)}
 return len(s.labels)==1&&(captureThread(t)||strings.HasPrefix(t,"FM"))
}
// Deltas are atomic for each metric family: membership or any reset invalidates
// the whole family. Exporter floats cannot preserve integers above 2^53.
func deltas(old,cur map[string]sample,app bool)(map[string]float64,bool){
 if len(old)==0||len(old)!=len(cur){return nil,false}
 out:=map[string]float64{};total:=false;other:=false
 for k,s:=range cur{
  p,ok:=old[k];if !ok||!validCounter(s,app)||s.value<p.value||s.value>9007199254740991||p.value>9007199254740991{return nil,false}
  if s.labels["thread"]=="Total"{total=true}else{other=true}
  out[k]=s.value-p.value
 }
 if total&&other{return nil,false};return out,true
}
func sameThreads(a,b map[string]sample)bool{if len(a)!=len(b)||len(a)==0{return false};for k:=range a{if _,ok:=b[k];!ok{return false}};return true}
func normalize(prev,cur *snapshot,mode string)[]model.Metric{
 out:=[]model.Metric{metric("suricata_up","state",1,nil)}
 for _,g:=range gauges{for _,s:=range cur.families[g.source]{
  if g.label==""&&len(s.labels)==0{out=append(out,metric(g.name,g.unit,s.value,nil))}
  if g.label!=""&&len(s.labels)==1&&s.labels[g.label]!=""{out=append(out,metric(g.name,g.unit,s.value,map[string]string{g.label:s.labels[g.label]}))}
 }}
 if prev==nil{return out}
 dt:=cur.at.Sub(prev.at).Seconds();du:=cur.uptime-prev.uptime
 // dump-counters is periodically refreshed, so allow bounded source clock skew.
 if dt<5||dt>45||du<=0||math.Abs(du-dt)>15{return out}
 if !sameThreads(prev.families["suricata_capture_kernel_packets_total"],cur.families["suricata_capture_kernel_packets_total"]){return out}
 for _,c:=range counters{
  f:=cur.families[c.source];app:=c.source=="suricata_app_layer_flows_total"
  d,ok:=deltas(prev.families[c.source],f,app);if !ok{continue}
  sums:=map[string]float64{};factor:=1.0;if c.name=="suricata_throughput_bps"{factor=8}
  for k,v:=range d{
   s:=f[k];rate:=v*factor/du;group:="";if app{group=s.labels["app"]}
   sums[group]+=rate
   if c.workers&&s.labels["thread"]!="Total"{out=append(out,metric(c.name+"_worker",c.unit,rate,map[string]string{"thread":s.labels["thread"]}))}
  }
  for k,v:=range sums{var l map[string]string;if app{l=map[string]string{"app":k}};out=append(out,metric(c.name,c.unit,v,l))}
 }
 if mode=="af_packet"{
  p:=cur.families["suricata_capture_kernel_packets_total"];d:=cur.families["suricata_capture_kernel_drops_total"]
  pd,pok:=deltas(prev.families["suricata_capture_kernel_packets_total"],p,false);dd,dok:=deltas(prev.families["suricata_capture_kernel_drops_total"],d,false)
  if pok&&dok&&sameThreads(p,d){
   var packets,drops float64;valid:=true
   for k,v:=range pd{if dd[k]>v{valid=false;break};packets+=v;drops+=dd[k]}
   if valid&&packets>0{out=append(out,metric("suricata_capture_drop_ratio","percent",100*drops/packets,nil))
    for k,v:=range pd{if v>0&&p[k].labels["thread"]!="Total"{out=append(out,metric("suricata_capture_drop_ratio_worker","percent",100*dd[k]/v,map[string]string{"thread":p[k].labels["thread"]}))}}
   }
  }
 }
 return out
}
func(a *Adapter) Collect(ctx context.Context,group string)(o model.Observation,err error){
 defer func(){if err!=nil{a.previous=nil}}()
 if group!="sensor"{return o,fmt.Errorf("unknown Suricata group")}
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,a.Endpoint,nil);if e!=nil{return o,e}
 res,e:=a.client.Do(req);if e!=nil{return o,fmt.Errorf("Suricata request failed")};defer res.Body.Close()
 if res.StatusCode!=200{return o,fmt.Errorf("Suricata HTTP %d",res.StatusCode)}
 f,e:=parse(res.Body);if e!=nil{return o,e}
 up,ok:=single(f,"suricata_up");if !ok||up!=1{return o,fmt.Errorf("Suricata unavailable")}
 uptime,ok:=single(f,"suricata_uptime_seconds");if !ok{return o,fmt.Errorf("missing Suricata uptime")}
 if len(f["suricata_capture_kernel_packets_total"])==0{return o,fmt.Errorf("missing Suricata capture counters")}
 cur:=&snapshot{time.Now().UTC(),uptime,f}
 o.CollectedAt=cur.at;o.Metrics=normalize(a.previous,cur,a.CaptureMode);a.previous=cur;return o,nil
}
