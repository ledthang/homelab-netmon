package aruba
import (
 "context"
 "github.com/ledthang/homelab-netmon/internal/adapters/generic"
 "github.com/ledthang/homelab-netmon/internal/model"
)
// Wireless vendor tables are deliberately deferred until the deployed firmware's schema is verified.
type Adapter struct{*generic.Adapter}
func(a *Adapter) Discover(ctx context.Context)(model.DeviceInfo,error){d,e:=a.Adapter.Discover(ctx);d.Adapter="aruba";return d,e}
