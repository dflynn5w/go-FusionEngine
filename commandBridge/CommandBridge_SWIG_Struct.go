package commandBridge

import (
	"encoding/xml"
	"time"
)

type SEIWGDeviceDetectionReport struct {
	XMLName xml.Name `xml:"DeviceDetectionReport"`
	DeviceDetectionRecord
}

type DeviceDetectionRecord struct {
	DeviceIdentification DeviceIdentification
	Target               Target
}

type DeviceIdentification struct {
	DeviceName     string `xml:"DeviceName"`
	DeviceCategory string `xml:"DeviceCategory"`
	DeviceType     string `xml:"DeviceType"`
}

type Target struct {
	ID               string `xml:"ID"`
	TargetLocation   TargetLocation
	Confidence       string
	Heading          Measurement
	Speed            Measurement
	UpdateTime       TimeZone
	TargetParameters []TargetParameter
}

type TargetLocation struct {
	LocationType LocationType
}

type TargetParameter struct {
	DataType string `xml:"DataType,attr"`
	Name     string
	Value    int
}

type TimeZone struct {
	Zone  string    `xml:"Zone,attr"`
	Value time.Time `xml:",chardata"`
}

type LocationType struct {
	GeodeticLocation   GeodeticLocation
	EllipseUncertainty EllipseUncertainty
}

type GeodeticLocation struct {
	Datum     string `xml:"Datum,attr"`
	Latitude  Measurement
	Longitude Measurement
	Altitude  Altitude
}

type Altitude struct {
	Reference string `xml:"Reference,attr"`
	Measurement
}

type EllipseUncertainty struct {
	Datum string `xml:"Datum,attr"`
	// TODO the Software Requirement Spec said these should be set to hard-coded values.
	MajorAxisLength_XY  Measurement // 36.8132 Meters
	MinorAxisLength_XY  Measurement // 8.6747 Meters
	MajorAxisAzimuth_XY Measurement // 8.6266 Degrees
}

type Measurement struct {
	Units string  `xml:"Units,attr"`
	Value float32 `xml:",chardata"`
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
	TargetID		int
	Latitude		float32
	Longitude		float32
	Altitude		float32
	Velocity		float32
	Heading			float32
	ThreatLevel		string
	TimeNow			*time.Time
	Classification	string
	output			[]string
	
}