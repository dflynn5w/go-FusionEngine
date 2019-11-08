package main

import (
	"encoding/xml"
	"io/ioutil"
	"sync"

	"go-SRIfusionEngine/commandBridge"
	"go-SRIfusionEngine/echodyne"
	"go-SRIfusionEngine/timeZero"
	"go-SRIfusionEngine/tracks"
	"go-SRIfusionEngine/witness"
	"go-SRIfusionEngine/deTect"

	//log "github.com/sirupsen/logrus"
	log "go-SRIfusionEngine/sirupsen/logrus"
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
	Source           []Source
	Destination      []Destination
	InstallationSite string `xml:"InstilationSite"`
}

//Source contains all the inputs relevant data
type Source struct {
	SourceName string
	SourceType SourceType
	Location   Location
	Outputs    []Outputs `xml:"Outputs"`
	IP         string   `xml:"IP"`
	Port       string   `xml:"Port"`
	User       string   `xml:"User"`
	Pass       string   `xml:"Password"`
	Parameters []string `xml:"Parameters"`
	AlarmID    int      `xml:"AlarmID"`
}
type Outputs struct{
	Name string `xml:"Name"`
	Type string  `xml:"Type"`
}

//Location Type is where the unit is
type Location struct {
	Latitude  float32 `xml:"Latitude"`
	Longitude float32 `xml:"Longitude"`
	Altitude  float32 `xml:"Altitude"`
	Bearing   float32 `xml:"Bearing"`
	Pitch     float32 `xml:"Pitch"`
}

//SourceType is the identifies the source on the network node
type SourceType struct {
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

//Track channels
var DestName []string
var DestChan []chan tracks.SRI_Track

//Alarm channels
var AlarmDestName []string
var AlarmChan []chan tracks.Alarm

var logLevel string

func main() {
	configFile := "config.xml"

	reed, err := ioutil.ReadFile(configFile)
	if err != nil {
		log.WithError(err).WithField("Unable to Read from the %s file", configFile)
	}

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

		switch destType {
		case "Witness":
			{
				copChan, err := MakeChan(destName)
				if err !=nil {
					log.Fatal(err)
				}
				go witness.WitnessConn(destAddr, destName, logLevel, copChan, &wg)
			}
		case "WitnessAlarm":
			{
				MakeAlarmChan(destName)
				//go witness.AlarmConn() TODO add this to witnesss
			}
		case "CommandBridge":
			{
				MakeChan(destName)
				go commandBridge.StartCB(destAddr, destName, logLevel, DestName, DestChan, &wg)
			}
		default:
			log.WithField("unknown destination in Configuration file, Please check your spelling of destination: %s", destType)
		}

	}

	wg.Add(len(config.Source))

	//for each source in file parse the source variables and define them
	for i := range config.Source {
		sourceIP := config.Source[i].IP
		sourcePort := config.Source[i].Port
		sourceType := config.Source[i].SourceType.Model
		// sourceAddr := config.Source[i].IP + ":" + config.Source[i].Port //for use in the future currently not used calling functions.
		lat0 := config.Source[i].Location.Latitude
		lon0 := config.Source[i].Location.Longitude
		alt0 := config.Source[i].Location.Altitude
		bearing := config.Source[i].Location.Bearing
		pitch := config.Source[i].Location.Pitch
		scripts := config.Source[i].Parameters
		outputs := config.Source[i].Outputs
		sourceName := config.Source[i].SourceName
		alarmID := config.Source[i].AlarmID

		//sourceType switch that calls specific connection functions based on source type
		switch sourceType {
		case "EchoGaurd":
			go echodyne.EchodyneListener(bearing, pitch, lat0, lon0, alt0, sourceName, sourceIP, logLevel, DestName, DestChan, scripts, &wg)
		case "TimeZero":
			go timeZero.TZConn(logLevel, sourceIP, sourcePort, sourceName, outputs, DestName, DestChan, &wg)
		case "SightLogix":
			go sightLogix.sightLogixListen(sourceName, sourceIP, sourcePort, alarmID, outputs, AlarmDestName, AlarmChan, &wg)
		case "DroneWatcher":
			go deTect.OpenConnection(sourceName, sourceIP, sourcePort, outputs, AlarmDestName, AlarmChan, &wg)
		default:
			log.WithField("unknown source in Configuration file, Please check the spelling of your source field for %s", sourceType)
		}
	}
	wg.Wait()
}

//called from ConfigReader func main() creates a destinationChan type and adds it to DestList
func makeChan(destName string)(c chan tracks.SRI_Track) {

	c := make(chan tracks.SRI_Track, 4000)

	DestChan = append(DestChan, c)

	return c, nil
}
//makes a channel for alarm type destinations adds to the alarm channel array and returns the channel for the destination to listen 
func makeAlarmChan(destName string)(c chan tracks.Alarm){
	
	c := make(chan tracks.Alarm, 4000)

	AlarmChan = append(AlarmChan, c)

	return c, nil
}


// this function is meant to the listed outputs of Source devices and make an individual array of channels for each Source to Write to 
func inputChanArr (outputs []Outputs)(outChans []chan {}interface){
	// take the output range over the outputs, define  
	var arr []chan {}interface
	for i,_ range outputs{
		o := outputs[i].Name
		for i,_ range DestName{
			if o == destname[i]{
				switch outputs[i].Type
				case "Alarm":
					arr = append(arr, AlarmChan[i])
				case "Track":
					arr = append(arr, DestChan[i])
				default:
				errors.New("Type of Output %s is unrecognized",o)
				return nil, err
			}
		} 
	}
	if arr == nil{
		return nil, errors.New("No Outputs listed match Destinations present in the Configuration file")
	}
	return arr, nil
}