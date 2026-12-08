package model

import "time"

type DeviceInfo struct {
 ID string
 Name string
 Description string
 Adapter string
}

type Group struct {
 Name string
 Interval time.Duration
 Optional bool // optional telemetry does not gate core readiness
}

type Kind string
const (
 Gauge Kind = "gauge"
 Counter Kind = "counter"
)

type Metric struct {
 Name string
 Unit string
 Labels map[string]string
 Kind Kind
 // Exactly one value is expected. Counters retain full integer precision.
 Integer *uint64
 Number *float64
}

type Observation struct {
 CollectedAt time.Time
 Metrics []Metric
 // Sensitive adapter detail stays out of generic snapshots and metric labels.
 Detail any `json:"-"`
}

type GroupState struct {
 Healthy bool
 LastAttempt time.Time
 LastSuccess time.Time
 Attempts uint64
 Errors uint64
 Observation *Observation
}
