package aruba
import("testing";"github.com/gosnmp/gosnmp")
func TestRadioMetrics(t *testing.T){
 ix:=".0.1.2.3.4.5.0"
 p:=[]gosnmp.SnmpPDU{{Name:radioRoot+".6"+ix,Type:gosnmp.Integer,Value:-92},{Name:radioRoot+".21"+ix,Type:gosnmp.Integer,Value:3},{Name:radioRoot+".8"+ix,Type:gosnmp.Integer,Value:101}}
 m:=radioMetrics(p);if len(m)!=2||*m[0].Number!=-92||*m[1].Integer!=3||m[0].Labels["ap"]!="00:01:02:03:04:05"{t.Fatal(m)}
}

func TestNoiseFloorMagnitude(t *testing.T){
 for _,tc:=range []struct{raw int;want float64;valid bool}{{98,-98,true},{97,-97,true},{-92,-92,true},{0,0,false},{151,0,false},{-151,0,false}}{
  m:=radioMetrics([]gosnmp.SnmpPDU{{Name:radioRoot+".6.0.1.2.3.4.5.0",Type:gosnmp.Integer,Value:tc.raw}})
  if !tc.valid{if len(m)!=0{t.Fatalf("raw %d: unexpected metric",tc.raw)};continue}
  if len(m)!=1||m[0].Number==nil||*m[0].Number!=tc.want||m[0].Unit!="dBm"{t.Fatalf("raw %d: %v",tc.raw,m)}
 }
}
