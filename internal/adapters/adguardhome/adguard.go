package adguardhome

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "math"
 "net/http"
 "net/url"
 "strings"
 "time"

 "github.com/ledthang/homelab-netmon/internal/model"
)

const Interval = 30*time.Second
const Freshness = 2*Interval+45*time.Second

type Adapter struct {
 ID, Endpoint, Username, Password string
 WindowHours int
 client *http.Client
}
func New(id,endpoint,user,password string,hours int)(*Adapter,error){
 u,e:=url.Parse(endpoint)
 if e!=nil||u.Scheme!="https"||u.Host==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Opaque!=""{return nil,fmt.Errorf("AGH endpoint must be an HTTPS base URL")}
 if user==""||password==""||strings.Contains(user,":"){return nil,fmt.Errorf("AGH credentials required")}
 if hours==0{hours=24};if hours<1||hours>2160{return nil,fmt.Errorf("AGH window must be 1–2160 hours")}
 return &Adapter{ID:id,Endpoint:strings.TrimRight(endpoint,"/"),Username:user,Password:password,WindowHours:hours,client:&http.Client{Timeout:10*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}},nil
}
func(a *Adapter) Close()error{a.client.CloseIdleConnections();return nil}
func(a *Adapter) Discover(context.Context)(model.DeviceInfo,error){return model.DeviceInfo{ID:a.ID,Adapter:"adguardhome",Description:"AdGuard Home"},nil}
func(a *Adapter) Groups()[]model.Group{return []model.Group{{Name:"status",Interval:Interval},{Name:"dns",Interval:Interval}}}
func(a *Adapter) get(ctx context.Context,path string,out any)error{
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,a.Endpoint+"/control/"+path,nil);if e!=nil{return fmt.Errorf("invalid AGH request")}
 req.SetBasicAuth(a.Username,a.Password);req.Header.Set("Accept","application/json")
 res,e:=a.client.Do(req);if e!=nil{return fmt.Errorf("AGH request failed")};defer res.Body.Close()
 if res.StatusCode!=200{return fmt.Errorf("AGH HTTP %d",res.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(res.Body,2*1024*1024+1));if e!=nil||len(b)>2*1024*1024{return fmt.Errorf("invalid AGH response size")}
 if json.Unmarshal(b,out)!=nil{return fmt.Errorf("invalid AGH JSON")};return nil
}
type stats struct{
 Units string `json:"time_units"`
 Queries *uint64 `json:"num_dns_queries"`
 Blocked *uint64 `json:"num_blocked_filtering"`
 SafeBrowsing *uint64 `json:"num_replaced_safebrowsing"`
 SafeSearch *uint64 `json:"num_replaced_safesearch"`
 Parental *uint64 `json:"num_replaced_parental"`
 Average *float64 `json:"avg_processing_time"`
 Buckets []uint64 `json:"dns_queries"`
 TopClients []map[string]uint64 `json:"top_clients"`
 TopQueried []map[string]uint64 `json:"top_queried_domains"`
 TopBlocked []map[string]uint64 `json:"top_blocked_domains"`
 UpstreamResponses []map[string]uint64 `json:"top_upstreams_responses"`
 UpstreamTimes []map[string]float64 `json:"top_upstreams_avg_time"`
}
func gauge(n,u string,x uint64)model.Metric{return model.Metric{Name:n,Unit:u,Kind:model.Gauge,Integer:&x}}
func real(n,u string,x float64)model.Metric{return model.Metric{Name:n,Unit:u,Kind:model.Gauge,Number:&x}}
func flag(v bool)uint64{if v{return 1};return 0}
func(a *Adapter) Collect(ctx context.Context,group string)(model.Observation,error){
 var o model.Observation
 switch group{
 case "status":
  var s struct{Running *bool `json:"running"`;Protection *bool `json:"protection_enabled"`}
  if e:=a.get(ctx,"status",&s);e!=nil{return o,e}
  if s.Running==nil||s.Protection==nil{return o,fmt.Errorf("missing AGH status")}
  o.Metrics=[]model.Metric{gauge("dns_running","state",flag(*s.Running)),gauge("dns_protection_enabled","state",flag(*s.Protection))}
 case "dns":
  var c struct{Enabled *bool `json:"enabled"`;Interval *uint64 `json:"interval"`}
  if e:=a.get(ctx,"stats/config",&c);e!=nil{return o,e}
  ms:=uint64(a.WindowHours)*3600000
  if c.Enabled==nil||!*c.Enabled||c.Interval==nil||*c.Interval<ms{return o,fmt.Errorf("AGH statistics disabled or insufficient retention")}
  var s stats
  if e:=a.get(ctx,fmt.Sprintf("stats?recent=%d",ms),&s);e!=nil{return o,e}
  if s.Queries==nil||s.Blocked==nil||*s.Blocked>*s.Queries{return o,fmt.Errorf("missing or invalid AGH totals")}
  // Require the expected number of hourly or daily buckets. This rejects
  // servers that ignore recent and return a differently sized retention window.
  expected:=a.WindowHours
  if s.Units=="days"{if expected%24!=0{return o,fmt.Errorf("incompatible daily stats window")};expected/=24}else if s.Units!="hours"{return o,fmt.Errorf("unknown AGH time units")}
  if len(s.Buckets)!=expected{return o,fmt.Errorf("unexpected AGH bucket count")}
  var sum uint64;for _,v:=range s.Buckets{if math.MaxUint64-sum<v{return o,fmt.Errorf("AGH bucket overflow")};sum+=v}
  if sum!=*s.Queries{return o,fmt.Errorf("AGH totals do not match buckets")}
  o.Metrics=[]model.Metric{gauge("dns_window_seconds","seconds",uint64(a.WindowHours)*3600),gauge("dns_queries","queries",*s.Queries),gauge("dns_blocked_filtering","queries",*s.Blocked)}
  o.Detail=makeDetail(s,a.WindowHours)
  o.Metrics=append(o.Metrics,real("dns_window_avg_qps","queries/s",float64(*s.Queries)/float64(a.WindowHours*3600)))
  for _,v:=range []struct{name string;value *uint64}{{"dns_safebrowsing",s.SafeBrowsing},{"dns_safesearch",s.SafeSearch},{"dns_parental",s.Parental}}{if v.value!=nil{o.Metrics=append(o.Metrics,gauge(v.name,"queries",*v.value))}}
  if *s.Queries>0{o.Metrics=append(o.Metrics,real("dns_block_ratio","percent",100*float64(*s.Blocked)/float64(*s.Queries)));if s.Average!=nil&&*s.Average>=0&& !math.IsInf(*s.Average,0){o.Metrics=append(o.Metrics,real("dns_avg_processing_ms","milliseconds",*s.Average*1000))}}
 default:return o,fmt.Errorf("unknown AGH group")
 }
 o.CollectedAt=time.Now().UTC();return o,nil
}
