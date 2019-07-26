package sightLogix

import (
	"encoding/xml"
	"time"
)

type Camera struct{
	XMLName                xml.Name `xml:"Camera"`
	CameraPrameters		CameraPrameters	
	CameraStatus		[]CameraStatus	
	ObjectStatus		[]ObjectStatus
	AlarmImage			AlarmImage
}

type CameraParameters struct {
	SerialNumber string `xml:"SerialNumber,attr"`
	MACAddress	string	`xml:"MACAddress"`
	ImagerType	string	`xml:"ImagerType"`
	ImagerSize	ImagerSize
	CameraName	string 	`xml:"CameraName"`
	Firmware		string	`xml:"Firmware"`
}

type ImagerSize struct{
	width	int
	height	int
}

type CameraStatus struct {
	Time 	time.Time
	Sensors	Sensors
	FanState	bool	`xml:"FanState"`
	FOV			float32	`xml:"FOV"`
	Bearing		Bearing	
	Position	Position
	PoleHeight	float32 `xml:"PoleHeight"`
	NightMode	bool	`xml:"NightMode"`
	Alarm		bool	`xml:"Alarm"`	
	Input		bool	`xml:"Input"`
	VideoSense	bool	`xml:"VideoSense"`
	ObjectCount	int		`xml:"ObjectCount"`
	AlarmedObjectCount	int	`xml:"AlarmedObjectCount"`
	CS 			string	`xml:"CS"`
}

type Sensors struct{
	Pressure	float32 `xml:"Pressure"`
	Tempature	float32	`xml:"Tempature"`
	ExtTemp		float32	`xml:"ExtTemp"`
	VCPU		float32	`xml:"VCPU"`
	VDDR		float32	`xml:"VDDR"`
	VLogic		float32	`xml:"VLogic"`
	VMain		float32	`xml:"VMain"`
	VCamera		float32	`xml:"VCamera"`
	Current		float32	`xml:"Current"`
}

type Bearing struct{
	
}