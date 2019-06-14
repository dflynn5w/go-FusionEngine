package witness

import (
	"encoding/xml"
	"time"
)

const (
	// DatumWGS84 constant
	DatumWGS84 string = "WGS84"
	// DeviceCategorySensor constant
	DeviceCategorySensor string = "Sensor"
	// DescriptionIntruder constant
	DescriptionIntruder string = "Intruder"
)

// DeviceDetectionReport is the ICD packet struct
type DeviceDetectionReport struct {
	XMLName                xml.Name `xml:"DeviceDetectionReport"`
	SecurityClassification string   `xml:"SecurityClassification"`
	DeviceDetectionRecord  DeviceDetectionRecord
}

// DeviceDetectionRecord element
type DeviceDetectionRecord struct {
	DeviceIdentification DeviceIdentification
	Target               []Target
}

// DeviceIdentification element
type DeviceIdentification struct {
	DeviceName     string `xml:"DeviceName"`
	DeviceCategory string `xml:"DeviceCategory"` //Hardcode these in *********************************************
	DeviceType     string `xml:"DeviceType"`
	SerialNumber   string `xml:"SerialNumber"`
	Base           string `xml:"Base"`
	Sector         string `xml:"Sector"`
}

// Target element that is an array
type Target struct {
	ID             int `xml:"ID"`
	TargetLocation TargetLocation
	Classification string `xml:"Classification"`
	Confidence     string `xml:"Confidence"`
	Heading        Measurement
	Speed          Measurement
	Description    string `xml:"Description"`
	UpdateTime     UpdateTime
}

// TargetLocation  (not currently being used)
type TargetLocation struct {
	LocationType LocationType
}

// LocationType (not currently being used)
type LocationType struct {
	GeodeticLocation GeodeticLocation
}

// GeodeticLocation model
type GeodeticLocation struct {
	Datum     string `xml:"Datum,attr"`
	Latitude  Measurement
	Longitude Measurement
	Altitude  Altitude
}

// Altitude element
type Altitude struct {
	Type      string `xml:"type,attr"`
	Reference string `xml:"Refrence,attr"`
	Measurement
}

// Measurement struct that is used for Altitude, lat, long, speed, heading
type Measurement struct {
	Units string  `xml:"Units,attr"`
	Value float32 `xml:",chardata"`
}

// UpdateTime model
type UpdateTime struct {
	Zone string `xml:"Zone,attr"`
	Time string `xml:",chardata"`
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
	output			[]string
	
}