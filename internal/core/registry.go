package core

import (
 "fmt"
 "github.com/ledthang/homelab-netmon/internal/adapter"
)

type Factory func() (adapter.Adapter, error)

// Registry is configured at startup, before polling begins.
type Registry struct { factories map[string]Factory }

func (r *Registry) Register(name string, f Factory) error {
 if name == "" || f == nil { return fmt.Errorf("invalid adapter registration") }
 if r.factories == nil { r.factories = make(map[string]Factory) }
 if _, ok := r.factories[name]; ok { return fmt.Errorf("duplicate adapter %q", name) }
 r.factories[name] = f
 return nil
}

func (r *Registry) Open(name string) (adapter.Adapter,error) {
 f,ok := r.factories[name]
 if !ok { return nil,fmt.Errorf("unknown adapter %q",name) }
 return f()
}
