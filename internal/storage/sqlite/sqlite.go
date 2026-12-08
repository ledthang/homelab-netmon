package sqlite

import (
 "context"
 "database/sql"
 "encoding/json"
 "fmt"
 "math"
 "time"
 _ "modernc.org/sqlite"
 "github.com/ledthang/homelab-netmon/internal/model"
 "github.com/ledthang/homelab-netmon/internal/storage"
)
type Store struct{db *sql.DB}
func Open(path string)(*Store,error){
 db,e:=sql.Open("sqlite",path);if e!=nil{return nil,e};db.SetMaxOpenConns(1)
 for _,q:=range []string{"PRAGMA journal_mode=WAL","PRAGMA synchronous=NORMAL","PRAGMA busy_timeout=5000","PRAGMA cache_size=-4096","PRAGMA auto_vacuum=INCREMENTAL",`CREATE TABLE IF NOT EXISTS samples(device TEXT NOT NULL, grp TEXT NOT NULL, metric TEXT NOT NULL, labels TEXT NOT NULL, ts INTEGER NOT NULL, value REAL NOT NULL, PRIMARY KEY(device,grp,metric,labels,ts)) WITHOUT ROWID`,`CREATE INDEX IF NOT EXISTS samples_ts ON samples(ts)`}{if _,e=db.Exec(q);e!=nil{db.Close();return nil,e}}
 return &Store{db},nil
}
func(s *Store) Close()error{return s.db.Close()}
func historyMetric(n string)bool{switch n{case "suricata_up","suricata_uptime","suricata_flow_memory","suricata_tcp_memory","suricata_reassembly_memory","suricata_capture_packets_rate","suricata_capture_drops_rate","suricata_throughput_bps","suricata_decoded_packets_rate","suricata_capture_errors_rate","suricata_alerts_rate","suricata_suppressed_alerts_rate","suricata_alert_overflow_rate","suricata_new_flows_rate","suricata_reassembly_gaps_rate","suricata_tcp_session_memcap_drops_rate","suricata_tcp_segment_memcap_drops_rate","suricata_emergency_events_rate","suricata_capture_drop_ratio", "dns_window_avg_qps","dns_queries","dns_blocked_filtering","dns_block_ratio","dns_avg_processing_ms","dns_running","dns_protection_enabled","dns_nodes_configured","dns_nodes_online","dns_nodes_covered","dns_cluster_complete","dns_window_seconds","dns_safebrowsing","dns_safesearch","dns_parental","interface_rx_unicast_packets_rate","interface_tx_unicast_packets_rate","interface_rx_multicast_packets_rate","interface_tx_multicast_packets_rate","interface_rx_broadcast_packets_rate","interface_tx_broadcast_packets_rate","interface_rx_rate","interface_tx_rate","cpu_load","cpu_load_5min","storage_total","storage_used","poe_budget","poe_consumption","poe_power","poe_voltage","poe_current","interface_oper_status","interface_admin_status":return true};return false}
func labels(l map[string]string)string{if len(l)==0{return "{}"};b,_:=json.Marshal(l);return string(b)}
func(s *Store) Record(ctx context.Context,device,group string,o model.Observation)error{
 tx,e:=s.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 stmt,e:=tx.PrepareContext(ctx,"INSERT OR IGNORE INTO samples(device,grp,metric,labels,ts,value) VALUES(?,?,?,?,?,?)");if e!=nil{return e};defer stmt.Close()
 for _,m:=range o.Metrics{if m.Kind!=model.Gauge||!historyMetric(m.Name){continue};var v float64;if m.Number!=nil{v=*m.Number}else if m.Integer!=nil{v=float64(*m.Integer)}else{continue};if math.IsNaN(v)||math.IsInf(v,0){continue};if _,e=stmt.ExecContext(ctx,device,group,m.Name,labels(m.Labels),o.CollectedAt.UnixMilli(),v);e!=nil{return e}}
 return tx.Commit()
}
func(s *Store) Query(ctx context.Context,q storage.Query)([]storage.Point,error){
 if q.Device==""||q.Metric==""||q.Bucket<time.Second||!q.To.After(q.From)||q.To.Sub(q.From)/q.Bucket>2000{return nil,fmt.Errorf("invalid history query")}
 bucket:=q.Bucket.Milliseconds()
 rows,e:=s.db.QueryContext(ctx,`SELECT (ts / ?) * ? AS bucket, min(value),max(value),avg(value),count(*) FROM samples WHERE device=? AND metric=? AND labels=? AND ts>=? AND ts<? GROUP BY bucket ORDER BY bucket`,bucket,bucket,q.Device,q.Metric,labels(q.Labels),q.From.UnixMilli(),q.To.UnixMilli());if e!=nil{return nil,e};defer rows.Close()
 out:=[]storage.Point{};for rows.Next(){var p storage.Point;var ts int64;if e=rows.Scan(&ts,&p.Min,&p.Max,&p.Avg,&p.Count);e!=nil{return nil,e};p.Time=time.UnixMilli(ts).UTC();out=append(out,p)};return out,rows.Err()
}
func(s *Store) Prune(ctx context.Context,before time.Time)error{
 // Bounded deletes limit individual transactions on small hosts.
 for i:=0;i<20;i++{r,e:=s.db.ExecContext(ctx,`DELETE FROM samples WHERE (device,grp,metric,labels,ts) IN (SELECT device,grp,metric,labels,ts FROM samples WHERE ts<? LIMIT 5000)`,before.UnixMilli());if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n<5000{break}}
 _,e:=s.db.ExecContext(ctx,"PRAGMA incremental_vacuum(128)");return e
}
