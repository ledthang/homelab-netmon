package storage

import (
 "context"
 "time"
 "github.com/ledthang/homelab-netmon/internal/model"
)
type Point struct{ Time time.Time; Min,Max,Avg float64; Count int64 }
type Query struct{ Device,Metric string; Labels map[string]string; From,To time.Time; Bucket time.Duration }
type Store interface{
 Record(context.Context,string,string,model.Observation)error
 Query(context.Context,Query)([]Point,error)
 Prune(context.Context,time.Time)error
 Close()error
}
