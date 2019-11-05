package tracks

import (
	"time"
)

//data that gets written and mashalled by output connections
type SRI_Track struct {
	SourceID       string
	TrackID        int16
	Latitude       float32
	Longitude      float32
	Altitude       float32
	Velocity       float32
	Heading        float32
	ThreatLevel    string
	TimeNow        *time.Time
	Classification string
	Output         string
}
type Alarm struct {
	SourceName string
	AlarmID    int
}
