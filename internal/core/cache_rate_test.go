package core

import (
 "errors"
 "testing"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)
func TestNoRateAcrossFailedPoll(t *testing.T){
 var c Cache
 now:=time.Now()
 c.Update("interfaces",now,sample(now,1000,0,"64"),nil)
 c.Update("interfaces",now.Add(time.Second),model.Observation{},errors.New("timeout"))
 next:=now.Add(2*time.Second)
 c.Update("interfaces",next,sample(next,3000,0,"64"),nil)
 if len(c.Snapshot()["interfaces"].Observation.Metrics)!=5{t.Fatal("rate crosses failure")}
 next=next.Add(time.Second)
 c.Update("interfaces",next,sample(next,4000,0,"64"),nil)
 if len(c.Snapshot()["interfaces"].Observation.Metrics)!=7{t.Fatal("rate did not recover")}
}
func TestAmbiguousCounter32(t *testing.T){
 now:=time.Now()
 a,b:=sample(now,1000,0,"32"),sample(now.Add(60*time.Second),2000,0,"32");speed:=uint64(1000000000);a.Metrics[4].Integer=&speed;b.Metrics[4].Integer=&speed;if len(DeriveRates(a,b).Metrics)!=5{t.Fatal("ambiguous wrap accepted")}
}
