package main

import (
	"encoding/xml"
	"fmt"
	"go-fusionEngine/tracks"
	"io/ioutil"
	"sync"

	"go-fusionEngine/commandBridge"
	"go-fusionEngine/echodyne"
	"go-fusionEngine/timeZero"
	"go-fusionEngine/witness"

	log "github.com/sirupsen/logrus"
	//log "go-fusionEngine/github.com/sirupsen/logrus"
)

/*//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
This function of this Program is to facilitate the transfer of track data from known sensors and input programs and transforming
this data in an resource efficent way with a scaleable architecture that creates an easy format for adding additional sensors and
additional destinations.  The main function of this program is to read a configuration file, parse the details of this file to call
the relevant functions with seperate go routines that initate the processes of reading/writing data
*/
//SFEConfig is the struct used to interpret the xml config file for each unique instalation
type SFEConfig struct {
	xml.Name         `xml:"SFEConfig"`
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

var Dest []interface{}
var DestName []string
var DestChan []chan tracks.SRI_Track

var logLevel string

func main() {
	configFile := "config.xml"

	reed, err := ioutil.ReadFile(configFile)
	if err != nil {
		log.WithError(err).WithField("Unable to Read from the %s file", configFile)
	}

	fmt.Println(reed)

	//for each destination in file parse and define vars and call function
	var config SFEConfig
	_ = xml.Unmarshal(reed, &config)
	if err != nil {
		log.WithField("unable to parse %s", configFile)
	}

	var wg sync.WaitGroup
	wg.Add(len(config.Destination))

	for i := range config.Destination {
		destType := config.Destination[i].DestType
		destAddr := config.Destination[i].DestIP + ":" + config.Destination[i].DestPort
		destName := config.Destination[i].DestName
		fmt.Println("Here")
		switch destType {
		case "Witness":
			{
				MakeChan(destName)
				fmt.Println("here")
				go witness.WitnessConn(destAddr, destName, logLevel, DestName, DestChan, &wg)
			}
		case "CommandBridge":
			{
				MakeChan(destName)
				go commandBridge.StartCB(destAddr, destName, logLevel, DestName, DestChan, &wg)
			}
		default:
			log.WithField("unknown destination in Configuration file, Please check your spelling of destination %s", destType)
		}

	}

	wg.Add(len(config.Device))

	fmt.Println(config)
	//for each device in file parse the device variables and define them
	for i := range config.Device {
		deviceIP := config.Device[i].IP
		devicePort := config.Device[i].Port
		deviceType := config.Device[i].DeviceType.Model
		//deviceAddr := config.Device[i].IP + ":" + config.Device[i].Port 		//for use in the future currently not used calling functions.
		lat0 := config.Device[i].Location.Latitude
		lon0 := config.Device[i].Location.Longitude
		alt0 := config.Device[i].Location.Altitude
		bearing := config.Device[i].Location.Bearing
		pitch := config.Device[i].Location.Pitch
		scripts := config.Device[i].Parameters
		outputs := config.Device[i].Outputs
		//deviceType switch that calls specific connection functions based on device typegit

		switch deviceType {
		case "EchoGaurd":
			go echodyne.EchodyneListener(bearing, pitch, lat0, lon0, alt0, deviceIP, logLevel, DestName, DestChan, outputs, scripts, &wg)
		case "Furuno":
			fmt.Println("furuno called") //TODO method to call to sart furuno radar
		case "TimeZero":
			go timeZero.TZConn(logLevel, deviceIP, devicePort, outputs, DestName, DestChan, &wg)
		case "SickLasers":
			fmt.Println("still need to write the sick laser coonection") // TODO Method for sick lasers
		case "DroneWatcher":
			fmt.Println("still need to write the dronewatcher") //TODO method for detect dronewatcher, dont any documentation
		default:
			log.WithField("unknown device in Configuration file, Please check the spelling of your device field for %s", deviceType)
		}
	}
	// need to put a wait functions Here for all of the outputs so the program doesnt just call all go routines the quit
	wg.Wait()

}

//called from ConfigReader func main() creates a destinationChan type and adds it to DestList
func MakeChan(destName string) {
	DestName = append(DestName, destName)

	c := make(chan tracks.SRI_Track, 4000)

	DestChan = append(DestChan, c)

}
