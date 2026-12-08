package adapter

import (
 "context"
 "github.com/ledthang/homelab-netmon/internal/model"
)

type Adapter interface {
 Discover(context.Context) (model.DeviceInfo, error)
 Groups() []model.Group
 Collect(context.Context, string) (model.Observation, error)
 Close() error
}
