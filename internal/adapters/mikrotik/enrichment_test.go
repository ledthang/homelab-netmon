package mikrotik
import("testing";"github.com/gosnmp/gosnmp")
func TestPoolUsage(t *testing.T){
 p:=[]gosnmp.SnmpPDU{{Name:poolRoot+".2.7",Type:gosnmp.OctetString,Value:[]byte("test")},{Name:poolRoot+".4.7",Type:gosnmp.Gauge32,Value:uint32(5)}}
 m:=extraMetrics("ip_pools",p);if len(m)!=1||*m[0].Integer!=5||m[0].Labels["pool_name"]!="test"{t.Fatal(m)}
}
