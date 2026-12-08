package core

import (
 "errors"
 "testing"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)

func TestCachePreservesLastSuccess(t *testing.T) {
 var c Cache
 now := time.Now()
 c.Update("ports",now,model.Observation{CollectedAt:now},nil)
 c.Update("ports",now.Add(time.Second),model.Observation{},errors.New("timeout"))
 g:=c.Snapshot()["ports"]
 if g.Healthy || g.Attempts!=2 || g.Errors!=1 || g.Observation==nil || !g.LastSuccess.Equal(now) { t.Fatalf("unexpected state: %+v",g) }
}
