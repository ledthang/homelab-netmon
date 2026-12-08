package adguardhome
import("sort";"math";"strings")
const maxEntries=100
type Entry struct{Name string `json:"name"`;Count uint64 `json:"count"`;Members int `json:"members"`}
type Upstream struct{Name string `json:"name"`;Responses uint64 `json:"responses"`;AverageMS *float64 `json:"average_ms,omitempty"`;Members int `json:"members"`}
type Detail struct{
 WindowHours int `json:"window_hours"`
 Approximate bool `json:"approximate"`
 Complete bool `json:"complete"`
 TopClients []Entry `json:"top_clients"`
 TopQueried []Entry `json:"top_queried_domains"`
 TopBlocked []Entry `json:"top_blocked_domains"`
 Upstreams []Upstream `json:"upstreams"`
}
func validName(n string)bool{return n!=""&&len(n)<=1024}
func add(a,b uint64)uint64{if math.MaxUint64-a<b{return math.MaxUint64};return a+b}
func counts(rows []map[string]uint64,domain bool)[]Entry{
 m:=map[string]Entry{}
 for _,row:=range rows{for n,v:=range row{if !validName(n){continue};if domain{n=strings.TrimSuffix(strings.ToLower(n),".")};if n==""{continue};e:=m[n];e.Name=n;e.Count=add(e.Count,v);e.Members=1;m[n]=e}}
 return sorted(m)
}
func sorted(m map[string]Entry)[]Entry{
 out:=make([]Entry,0,len(m));for _,v:=range m{out=append(out,v)}
 sort.Slice(out,func(i,j int)bool{if out[i].Count==out[j].Count{return out[i].Name<out[j].Name};return out[i].Count>out[j].Count})
 if len(out)>maxEntries{out=out[:maxEntries]};return out
}
func makeDetail(s stats,hours int)*Detail{
 d:=&Detail{WindowHours:hours,Approximate:true,Complete:s.TopClients!=nil&&s.TopQueried!=nil&&s.TopBlocked!=nil&&s.UpstreamResponses!=nil&&s.UpstreamTimes!=nil,TopClients:counts(s.TopClients,false),TopQueried:counts(s.TopQueried,true),TopBlocked:counts(s.TopBlocked,true)}
 times:=map[string]float64{};for _,row:=range s.UpstreamTimes{for n,v:=range row{if v>=0&&!math.IsInf(v*1000,0)&&!math.IsNaN(v){times[n]=v*1000}}}
 for _,e:=range counts(s.UpstreamResponses,false){u:=Upstream{Name:e.Name,Responses:e.Count,Members:1};if v,ok:=times[e.Name];ok{u.AverageMS=&v};d.Upstreams=append(d.Upstreams,u)}
 return d
}
func mergeDetails(ds []*Detail,hours int,complete bool)*Detail{
 d:=&Detail{WindowHours:hours,Approximate:true,Complete:complete}
 clients,queried,blocked:=map[string]Entry{},map[string]Entry{},map[string]Entry{}
 merge:=func(dst map[string]Entry,src []Entry){for _,e:=range src{v:=dst[e.Name];v.Name=e.Name;v.Count=add(v.Count,e.Count);v.Members+=e.Members;dst[e.Name]=v}}
 type acc struct{u Upstream;weighted float64;missing bool}
 ups:=map[string]acc{}
 for _,s:=range ds{if !s.Complete{d.Complete=false};merge(clients,s.TopClients);merge(queried,s.TopQueried);merge(blocked,s.TopBlocked)
 for _,u:=range s.Upstreams{a:=ups[u.Name];a.u.Name=u.Name;a.u.Responses=add(a.u.Responses,u.Responses);a.u.Members+=u.Members;if u.AverageMS==nil&&u.Responses>0{a.missing=true}else if u.AverageMS!=nil{a.weighted+=*u.AverageMS*float64(u.Responses)};ups[u.Name]=a}}
 d.TopClients=sorted(clients);d.TopQueried=sorted(queried);d.TopBlocked=sorted(blocked)
 for _,a:=range ups{if !a.missing&&a.u.Responses>0{v:=a.weighted/float64(a.u.Responses);a.u.AverageMS=&v};d.Upstreams=append(d.Upstreams,a.u)}
 sort.Slice(d.Upstreams,func(i,j int)bool{if d.Upstreams[i].Responses==d.Upstreams[j].Responses{return d.Upstreams[i].Name<d.Upstreams[j].Name};return d.Upstreams[i].Responses>d.Upstreams[j].Responses})
 if len(d.Upstreams)>maxEntries{d.Upstreams=d.Upstreams[:maxEntries]};return d
}
