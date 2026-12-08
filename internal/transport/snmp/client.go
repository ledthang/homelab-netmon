package snmp

import (
 "context"
 "fmt"
 "time"
 "github.com/gosnmp/gosnmp"
)

type Reader interface {
 Get(context.Context, []string) ([]gosnmp.SnmpPDU,error)
 Walk(context.Context,string) ([]gosnmp.SnmpPDU,error)
}

type Client struct {
 Host string
 Port uint16
 Community string
 Timeout time.Duration
}

func (c Client) open(ctx context.Context) (*gosnmp.GoSNMP,error) {
 port:=c.Port; if port==0 {port=161}
 timeout:=c.Timeout; if timeout<=0 {timeout=3*time.Second}
 g:=&gosnmp.GoSNMP{Target:c.Host,Port:port,Community:c.Community,Version:gosnmp.Version2c,Timeout:timeout,Retries:1,MaxRepetitions:10,Context:ctx}
 if err:=g.Connect();err!=nil{return nil,fmt.Errorf("SNMP connection failed")}
 return g,nil
}

func(c Client) Get(ctx context.Context,oids []string)([]gosnmp.SnmpPDU,error){
 g,e:=c.open(ctx);if e!=nil{return nil,e};defer g.Conn.Close()
 p,e:=g.Get(oids);if e!=nil||p==nil||p.Error!=gosnmp.NoError{return nil,fmt.Errorf("SNMP GET failed")}
 return p.Variables,nil
}
func(c Client) Walk(ctx context.Context,root string)([]gosnmp.SnmpPDU,error){
 g,e:=c.open(ctx);if e!=nil{return nil,e};defer g.Conn.Close()
 out:=[]gosnmp.SnmpPDU{}
 e=g.BulkWalk(root,func(p gosnmp.SnmpPDU)error{if len(out)>=10000{return fmt.Errorf("SNMP row limit exceeded")};out=append(out,p);return nil})
 if e!=nil{return nil,fmt.Errorf("SNMP walk failed")};return out,nil
}
