package main

import (
	"encoding/xml"
	"time"
)

//SFEConfig is the struct used to interpret the xml config file for each unique instalation
type SFEConfig struct {
	XMLName          xml.Name `xml:"FusionEngine"̀`
	Device           []Device
	Destination      []Destination
	InstallationSite string `xml:"InstilationSite"`
}

//Device contains all the inputs relevant data
type Device struct {
	DeviceType DeviceType
	Location   Location
	Outputs    []string `xml:"Outputs"`
	IP         string   `xml:"IP"`
	Port       string   `xml:"Port"`
	User       string   `xml:"User"`
	Pass       string   `xml:"Password"`
	Parameters []string `xml:"Parameters"`
}

//Location Type is where the unit is
type Location struct {
	Latitude  float32 `xml:"Latitude"`
	Longitude float32 `xml:"Longitude"`
	Altitude  float32 `xml:"Altitude"`
	Bearing   float32 `xml:"Bearing"`
	Pitch     float32 `xml:"Pitch"`
}

//DeviceType is the identifies the device on the network node
type DeviceType struct {
	Model           string `xml:"Model"`
	SerialNumber    string `xml:"SerialNumber"`
	FirmwareVersion string `xml:"FirmwareVersion"`
}

//Destination is the Output information for where data is being sent
type Destination struct {
	DestName string `xml:"DestinationName"`
	DestType string `xml:"DestinationType"`
	DestIP   string `xml:"IP"`
	DestPort string `xml:"Port"`
}

//data that gets written and mashalled by output connections 
type SRI_Track struct{
	DeviceID		string
	TrackID			int16
	Latitude		float32
	Longitude		float32
	Altitude		float32
	Velocity		float32
	Heading			float32
	ThreatLevel		string
	TimeNow			*time.Time
	Classification	string
	output			string
	
}

//Destinations holds the array of Destinations to be searched thorough to dynamically assign locations to different channels
type Destinations struct {
	arrayOfChan []destChan
}

type destChan struct {
	Name  		  string
	Channel 	  chan 		 SRI_Track
}

