package generic
import (
 "testing"
 "github.com/gosnmp/gosnmp"
)
func TestSparseCounter64(t *testing.T){
 base:=[]gosnmp.SnmpPDU{{Name:ifTable+".2.24",Type:gosnmp.OctetString,Value:[]byte("synthetic")},{Name:ifTable+".10.24",Type:gosnmp.Counter32,Value:uint(10)}}
 ext:=[]gosnmp.SnmpPDU{{Name:ifXTable+".6.24",Type:gosnmp.Counter64,Value:uint64(9007199254740993)}}
 for _,m:=range Interfaces(base,ext){if m.Name=="interface_rx_bytes"{if *m.Integer!=9007199254740993||m.Labels["counter_bits"]!="64"||m.Labels["if_index"]!="24"{t.Fatal(m)};return}}
 t.Fatal("missing counter")
}
