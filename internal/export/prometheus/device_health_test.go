package prometheus
import (
 "strings"
 "testing"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)
func TestOptionalDoesNotGateDevice(t *testing.T){
 now:=time.Now();groups:=[]model.Group{{Name:"system",Interval:time.Minute},{Name:"optional",Interval:time.Minute,Optional:true}}
 states:=map[string]model.GroupState{"system":{Healthy:true,LastSuccess:now}}
 d:=map[string]Device{"synthetic":{Adapter:"generic",Groups:groups,States:states}}
 var b strings.Builder;Write(&b,d,now)
 if !strings.Contains(b.String(),`netmon_device_up{adapter="generic",device="synthetic"} 1`){t.Fatal(b.String())}
 b.Reset();states["system"]=model.GroupState{Healthy:true,LastSuccess:now.Add(-5*time.Minute)};Write(&b,d,now)
 if !strings.Contains(b.String(),`netmon_device_up{adapter="generic",device="synthetic"} 0`){t.Fatal(b.String())}
}
