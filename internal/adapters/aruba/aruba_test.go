package aruba
import("testing";"github.com/gosnmp/gosnmp")
func TestRadioMetrics(t *testing.T){
 ix:=".0.1.2.3.4.5.0"
 p:=[]gosnmp.SnmpPDU{{Name:radioRoot+".6"+ix,Type:gosnmp.Integer,Value:-92},{Name:radioRoot+".21"+ix,Type:gosnmp.Integer,Value:3},{Name:radioRoot+".8"+ix,Type:gosnmp.Integer,Value:101}}
 m:=radioMetrics(p);if len(m)!=2||*m[0].Number!=-92||*m[1].Integer!=3||m[0].Labels["ap"]!="00:01:02:03:04:05"{t.Fatal(m)}
}
