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

func TestPacketCounterCoverage(t *testing.T){
 base:=[]gosnmp.SnmpPDU{{Name:ifTable+".2.24",Type:gosnmp.OctetString,Value:[]byte("synthetic")}}
 ext:=[]gosnmp.SnmpPDU{{Name:ifXTable+".8.24",Type:gosnmp.Counter64,Value:uint64(100)},{Name:ifXTable+".2.24",Type:gosnmp.Counter32,Value:uint(10)},{Name:ifXTable+".5.24",Type:gosnmp.Counter32,Value:uint(20)}}
 found:=map[string]string{}
 for _,m:=range Interfaces(base,ext){found[m.Name]=m.Labels["counter_bits"]}
 if found["interface_rx_multicast_packets"]!="64"||found["interface_tx_broadcast_packets"]!="32"{t.Fatal(found)}
 if _,ok:=found["interface_rx_broadcast_packets"];ok{t.Fatal("invented unsupported counter")}
}
