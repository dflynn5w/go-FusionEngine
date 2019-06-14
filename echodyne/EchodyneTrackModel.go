package echodyne

import (
	"time"
)

// These models were ported over from the C code from echodyne, and their ICD for a Tracks Data Packet
type tracksPacketHeader struct {
	packetStartTag   string
	packetSizeBytes  uint32
	nTracks          uint32
	systemTimeDays   uint32
	systemTimeMillis uint32
}

type echodyneTrack struct {
	id                     uint32
	state                  uint32
	azestDegrees           float32
	elestDegrees           float32
	restMeters             float32
	xest                   float32
	yest                   float32
	zest                   float32
	velxestMetersPerSecond float32
	velyestMetersPerSecond float32
	velzestMetersPerSecond float32
	// there are more fields in the ICD, but we don't care about those for now
}

type Echodata struct {
	TrackId   float32
	Latatude  float32
	Longitude float32
	Altitude  float32
	Speed     float32
	Bearing   float32
	DeviceID  float32
	Time      time.Time
}
//Destinations holds the array of Destinations to be searched thorough to dynamically assign locations to different buffers
type Destinations struct {
	destinationChan []destinationChan
}

type destinationChan struct {
	Name  		  string
	Channel 	  chan 		 SRI_Track

} 

type SRI_Track struct{
	DeviceID		string
	TrackID			int
	Latitude		float32
	Longitude		float32
	Altitude		float32
	Velocity		float32
	Heading			float32
	ThreatLevel		string
	TimeNow			*time.Time
	Classification	string
	Output			string
	
}