package main

import (
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"os"

	"witness"
	"commandBridge"
	"timeZero"
	"echodyne"

	log "github.com/sirupsen/logrus"
)

/*//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
This function of this Program is to facilitate the transfer of track data from known sensors and input programs and transforming
this data in an resource efficent way with a scaleable architecture that creates an easy format for adding additional sensors and
additional destinations.  The main function of this program is to read a configuration file, parse the details of this file to call
the relevant functions with seperate go routines that initate the processes of reading/writing data
*/

//Dest is the global slice of destination channels
var Dest Destinations;

var logLevel string 

func main() {
	configFile := "config.xml"
	//open config
	of, err := os.Open(configFile)
	if err != nil {
		log.WithField("unable to open %s", configFile)
	}
	defer of.Close()



	//read in file
	bytes, err := ioutil.ReadAll(of)
	if err != nil {
		log.WithError(err).WithField("Unable to Read from the %s file", configFile)
	}
		//for each destination in file parse and define vars and call function
	var destination []Destination
	var wg sync.WaitGroup()
	wg.Add(len(destination))
	destData := xml.Unmarshal(bytes, destination)
	for i := range destination {
		destType := destination[i].DestType
		destAddr := destination[i].DestIP + ":" + destination[i].DestPort
		destName := destination[i].DestName
	
		switch destType {
		case "Witness":
			{
				go witness.WitnessConn(destAddr, destName, logLevel, Dest, &wg)
				MakeChan(destName)
			}
		case "CommandBridge":
			{
				go commandBridge.StartCB(destAddr, destName, logLevel, Dest, &wg)
				MakeChan(destName)
			}
		default:
			log.WithField("unknown destination in Configuration file, Please check your spelling of destination %s", destType)
		}

	}
	
	
	var device []Device

	wg.Add(len(device))
	sensorData := xml.Unmarshal(bytes, device)
	//for each device in file parse the device variables and define them
	for i := range device{
		deviceIP := device[i].IP
		devicePort := device[i].Port
		deviceType := device[i].DeviceType.Model
		deviceAddr := device[i].IP + ":" + device[i].Port
		lat0 := device[i].Location.Latitude
		lon0 := device[i].Location.Longitude
		alt0 := device[i].Location.Altitude
		bearing := device[i].Location.Bearing
		pitch := device[i].Location.Pitch
		scripts := device[i].Parameters
		outputs := device[i].Outputs
		//deviceType switch that calls specific connection functions based on device typegit 

		switch deviceType {
		case "EchoGaurd":
			go echodyne.EchodyneListener(bearing, pitch, lat0, lon0, alt0, deviceIP , logLevel, Dest, outputs, scripts, &wg)
		case "Furuno":
			fmt.Println("furuno called") //TODO method to call to sart furuno radar
		case "TimeZero":
			go timeZero.TZConn(logLevel, deviceIP, devicePort, outputs, Dest, &wg)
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
func MakeChan(destName string){
	c := make(chan SRI_Track, 4000)
	
	var r [1]Destinations


	[1]r = Name: destName, Channel: c


		
	
	
																		
	
	
	//append the DestList slice with c, the new destinationChan type 
	append(Dest, r) 
		// if err != nil{
		// 	log.WithError(err).WithField("unable to add %s to Destination slice", destName)
		// }
}

// imConfusedasTOhowTHISworks := destinationChan{
// 	Name: destName, 
// 	Channel: c, 
// }