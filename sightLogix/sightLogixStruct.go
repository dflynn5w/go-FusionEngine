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
	AlarmImage			[]AlarmImage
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
	Time 	time.Time	`xml:"Time,attr"`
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
	Yaw		float32	`xml:"Yaw"`
	Tilt	float32	`xml:"Tilt"`
}

type Position struct{
	Lat		float32	`xml:"Lat"`
	Long	float32	`xml:"Long"`
	Elev	float32	`xml:"Elev"`
}

type ObjectStatus struct{
	Frame 	int 	`xml:"Frame,attr"`
	Objects	int 	`xml:"Objects,attr"`
	Object	[]Object
}

type Object struct{
	ID		int		`xml:"ID,attr"`
	Alarmed	bool	`xml:'Alarmed,attr"`
	CreateTime	time.Time	`xml:"CreateTime,attr"`
	Entered		bool	`xml:"Entered"`
	Exited		bool	`xml:"Exited"`
	Size 	Size
	Heading		float32	`xml:"Heading"`
	Speed		float32	`xml:"Speed"`
	Time		time.Time 	`xml:"Time"`
	Zone		string	`xml:"Zone"`
	AlarmZone	string	`xml:"AlarmZone"`
	AlarmRule	string	`xml:"AlarmRule"`
	Postition	Position 


}

type Size struct{
	Height	float32	`xml:"Height"`	
}

////Example xmls conflict with documentation Fuck whoever wrote this xml Struct
// type TargetPosition struct{
// 	Lat		float32		`xml:"Lat"`
// 	Long	float32		`xml:"Long"`
// 	Altitude	float32	`xml:"Altitude"`
// }

type AlarmImage struct{
	Time 	time.Time	`xml:"Time,attr"`
	Frame	int 		`xml:"Frame"`
	I		[]string	`xml:"I"`
}