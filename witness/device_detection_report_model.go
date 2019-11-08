package witness

import (
	"encoding/xml"
)

const (
	// DatumWGS84 constant
	DatumWGS84 string = "WGS84"
	// DeviceCategorySensor constant
	DeviceCategorySensor string = "Sensor"
	// DescriptionIntruder constant
	DescriptionIntruder string = "Intruder"
)

//DeviceDetectionReport is the ICD packet struct
type DeviceDetectionReport struct {
	XMLName                xml.Name `xml:"DeviceDetectionReport"`
	xmlsXs                 string   `xml:"xmls:xs,attr"`
	SecurityClassification string   `xml:"SecurityClassification"`
	DeviceDetectionRecord  DeviceDetectionRecord
}

//DeviceDetectionRecord element
type DeviceDetectionRecord struct {
	DeviceIdentification DeviceIdentification
	Target               []Target
}

//DeviceIdentification element
type DeviceIdentification struct {
	DeviceName     string `xml:"DeviceName"`
	DeviceCategory string `xml:"DeviceCategory"` //Hardcode these in *********************************************
	DeviceType     string `xml:"DeviceType"`
	SerialNumber   string `xml:"SerialNumber"`
	Base           string `xml:"Base"`
	Sector         string `xml:"Sector"`
}

//Target element that is an array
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

//TargetLocation element completely useless
type TargetLocation struct {
	LocationType LocationType
}

//LocationType is also fucking useless
type LocationType struct {
	GeodecticLocation GeodecticLocation
}

//GeodecticLocation fun to say
type GeodecticLocation struct {
	Datum     string `xml:"Datum"`
	Latitude  Measurement
	Longitude Measurement
	Altitude  Altitude
}

//Altitude element
type Altitude struct {
	xs          string `xml:"xs:type,attr"`
	Reference   string `xml:"Refrence,attr"`
	Measurement Measurement
}

//Measurement struct that is used for Altitude, lat, long, speed, heading, thats it
type Measurement struct {
	Units string  `xml:"Units,attr"`
	Value float32 `xml:",chardata"`
}

//UpdateTime super key bro
type UpdateTime struct {
	Zone string `xml:"Zone,attr"`
	Time string `xml:",chardata" `
}

/*/////////////////////////////////////////////////////////////////////////////////
Below is the ICD-001 Alarm Trigger Struct used to to send the ICD-001 External
trigger an event in Navtech Witness Advance Gaurd software.
*/ /////////////////////////////////////////////////////////////////////////////////
type ExternalTriggerCommand struct {
	MsgTimeStamp string `xml:"MsgTimeStamp,attr"`
	MsgId        int    `xml:"MsgId,attr"`
	TriggerId    int    `xml:"TriggerId,attr"`
	Enable       bool   `xml:"Enable,attr"`
	Timeout      int    `xml:"Timeout,attr"`
	Xmlns        string `xml:"xmlns,attr"`
	Sender       Sender
}

type Sender struct {
	SenderId       string `xml:"SenderId,attr"`
	NetworkAddress string `xml:"NetworkAddress,attr"`
	NetworkPort    string `xml:"NetworkPort,attr"`
}
