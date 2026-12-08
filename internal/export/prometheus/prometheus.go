package prometheus

import (
 "fmt"
 "io"
 "sort"
 "strconv"
 "strings"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)

type Device struct {
 Adapter string
 Groups []model.Group
 States map[string]model.GroupState
}

func escape(s string)string{return strings.NewReplacer("\\","\\\\","\n","\\n","\"","\\\"").Replace(s)}
func valid(s string)bool{if s==""{return false};for i,r:=range s{if !(r=='_'||r>='a'&&r<='z'||r>='A'&&r<='Z'||i>0&&r>='0'&&r<='9'){return false}};return true}
func emit(w io.Writer,n string,l map[string]string,v string){
 keys:=make([]string,0,len(l));for k:=range l{if valid(k){keys=append(keys,k)}};sort.Strings(keys)
 parts:=make([]string,0,len(keys));for _,k:=range keys{parts=append(parts,k+"=\""+escape(l[k])+"\"")}
 fmt.Fprintf(w,"%s{%s} %s\n",n,strings.Join(parts,","),v)
}
func labels(id,adapter,group string)map[string]string{return map[string]string{"device":id,"adapter":adapter,"group":group}}
func Write(w io.Writer,devices map[string]Device,now time.Time){
 for id,d:=range devices{for _,g:=range d.Groups{
  s,ok:=d.States[g.Name];fresh:=ok&&s.Healthy&&!s.LastSuccess.IsZero()&&!s.LastSuccess.After(now.Add(10*time.Second))&&now.Sub(s.LastSuccess)<=2*g.Interval+45*time.Second
  l:=labels(id,d.Adapter,g.Name);up:="0";if fresh{up="1"};emit(w,"netmon_group_up",l,up)
  if !s.LastSuccess.IsZero(){emit(w,"netmon_group_last_success_timestamp_seconds",l,strconv.FormatInt(s.LastSuccess.Unix(),10))}
  if !fresh||s.Observation==nil{continue}
  for _,m:=range s.Observation.Metrics{
   // Export only normalized gauges. Counter deltas are already calculated
   // by Netmon; exporting stale repeated counters would distort downstream rates.
   if m.Kind!=model.Gauge||!valid(m.Name){continue}
   v:="";if m.Integer!=nil{v=strconv.FormatUint(*m.Integer,10)}else if m.Number!=nil{v=strconv.FormatFloat(*m.Number,'g',-1,64)}else{continue}
   ml:=labels(id,d.Adapter,g.Name);for k,x:=range m.Labels{if _,reserved:=ml[k];!reserved{ml[k]=x}}
   emit(w,"netmon_"+m.Name,ml,v)
  }
 }}
}
