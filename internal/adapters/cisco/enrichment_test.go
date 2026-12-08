package cisco
import(
 "testing"
 "github.com/gosnmp/gosnmp"
)
func TestMemoryPool(t *testing.T){
 p:=[]gosnmp.SnmpPDU{{Name:memoryRoot+".2.1",Type:gosnmp.OctetString,Value:[]byte("Processor")},{Name:memoryRoot+".5.1",Type:gosnmp.Gauge32,Value:uint32(100)},{Name:memoryRoot+".6.1",Type:gosnmp.Gauge32,Value:uint32(200)},{Name:memoryRoot+".5.2",Type:gosnmp.Gauge32,Value:uint32(100)}}
 m:=extraMetrics("memory",p);if len(m)!=3||*m[2].Integer!=300||m[2].Labels["pool"]!="1"{t.Fatal(m)}
}
func TestPoEPortIdentity(t *testing.T){
 p:=[]gosnmp.SnmpPDU{{Name:poePowerRoot+".9.2.7",Type:gosnmp.Gauge32,Value:uint32(9500)}}
 m:=extraMetrics("poe_port_power",p);if len(m)!=1||*m[0].Number!=9.5||m[0].Labels["pse_group"]!="2"||m[0].Labels["pse_port"]!="7"||m[0].Labels["if_index"]!=""{t.Fatal(m)}
}
func TestInvalidTemperature(t *testing.T){
 p:=[]gosnmp.SnmpPDU{{Name:temperatureRoot+".3.1",Type:gosnmp.Gauge32,Value:uint32(0)},{Name:temperatureRoot+".6.1",Type:gosnmp.Integer,Value:5}}
 m:=extraMetrics("temperature",p);if len(m)!=1||m[0].Name!="temperature_state"{t.Fatal(m)}
}
