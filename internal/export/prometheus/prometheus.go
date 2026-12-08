package prometheus

import (
 "fmt"
 "io"
 "math"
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
 families:=map[string]*strings.Builder{}
 write:=func(n string,l map[string]string,v string){b:=families[n];if b==nil{b=&strings.Builder{};families[n]=b};emit(b,n,l,v)}
 for id,d:=range devices{
 requiredUp:=true;requiredCount:=0
 for _,g:=range d.Groups{
  s,ok:=d.States[g.Name];fresh:=ok&&s.Healthy&&!s.LastSuccess.IsZero()&&!s.LastSuccess.After(now.Add(10*time.Second))&&now.Sub(s.LastSuccess)<=2*g.Interval+45*time.Second
  if !g.Optional{requiredCount++;if !fresh{requiredUp=false}}
  l:=labels(id,d.Adapter,g.Name);up:="0";if fresh{up="1"};write("netmon_group_up",l,up)
  if !s.LastSuccess.IsZero(){write("netmon_group_last_success_timestamp_seconds",l,strconv.FormatInt(s.LastSuccess.Unix(),10))}
  if !fresh||s.Observation==nil{continue}
  for _,m:=range s.Observation.Metrics{
   // Export only normalized gauges. Counter deltas are already calculated
   // by Netmon; exporting stale repeated counters would distort downstream rates.
   if m.Kind!=model.Gauge||!valid(m.Name){continue}
   v:="";if m.Integer!=nil{v=strconv.FormatUint(*m.Integer,10)}else if m.Number!=nil&&!math.IsNaN(*m.Number)&&!math.IsInf(*m.Number,0){v=strconv.FormatFloat(*m.Number,'g',-1,64)}else{continue}
   ml:=labels(id,d.Adapter,g.Name);for k,x:=range m.Labels{if _,reserved:=ml[k];!reserved{ml[k]=x}}
   write("netmon_"+m.Name,ml,v)
  }
 }
 up:="0";if requiredUp&&requiredCount>0{up="1"};write("netmon_device_up",map[string]string{"device":id,"adapter":d.Adapter},up)
 }
 names:=make([]string,0,len(families));for n:=range families{names=append(names,n)};sort.Strings(names);for _,n:=range names{fmt.Fprintf(w,"# TYPE %s gauge\n",n);io.WriteString(w,families[n].String())}
}
