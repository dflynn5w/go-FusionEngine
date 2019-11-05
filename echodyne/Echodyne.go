package echodyne

// #cgo CFLAGS: -g -Wall
// #include <stdlib.h>
// #include "RadarXYZ2LatLonHeight.h"
import "C"
import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"go-SRIfusionEngine/tracks"
	"math"
	"net"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

var bearing, pitch, lat0, lon0, alt0 float32
var sourceIP string
var logLevel string

func EchodyneListener(bearing, pitch, lat0, lon0, alt0 float32, sourceName, sourceIP, logLevel string, DestName []string, DestChan []chan tracks.SRI_Track, scripts []string, wg *sync.WaitGroup) {
	// set up log
	l, err := log.ParseLevel(logLevel)
	if err != nil {
		log.Error("invalid log-level provided, defaulting to info")
		log.SetLevel(log.InfoLevel)
	} else {
		log.SetLevel(l)
	}

	//radar connection function calls radar, sends set up scripts and waits for the  "OK" response sets up <tracktrack> connection
	radarAddr := sourceIP + ":23"
	// set up connections and listen for packtets back
	lc, err := net.Dial("tcp", radarAddr)
	if err != nil {
		log.WithField("RadarAddr", radarAddr).Fatal("unable to connect to radar")
	}
	//Write individual radar setup scripts
	for i := range scripts {

		m := []byte(scripts[i])
		_, err := lc.Write(m)
		if err != nil {
			log.WithField("Unable to write setup scripts to Radar %s", radarAddr)
		}

		r := bufio.NewReaderSize(lc, 200)
		echoPacket := make([]byte, 200)

		//reads from connection
		_, err = r.Read(echoPacket)
		if err != nil {
			log.WithField("RadarAddr", radarAddr).Fatal("could not read returning radar packets")
		}
		trackTag := echoPacket[0:2]
		// confirm the script ran and returned  'OK'
		if "OK" != string(trackTag[0:12]) {
			log.WithField("unsucessful attempt to run the startup scripts on %s", sourceIP)
		}

	}
	lc.Close()
	//now that the radar has been started with the correct scripts set up the track packet listener
	go echoTracks(bearing, pitch, lat0, lon0, alt0, sourceName, sourceIP, logLevel, DestName, DestChan)
	// go echoStatus(bearing, pitch, lat0, lon0, alt0, sourceName, sourceIP, logLevel, DestName, DestChan, scripts, wg)
}

//sets up connection with "track" port, parses messages from radar and writes to output channels
func echoTracks(bearing float32, pitch float32, lat0 float32, lon0 float32, alt0 float32, sourceName string, sourceIP string, logLevel string, DestName []string, DestChan []chan tracks.SRI_Track) {

	l, err := log.ParseLevel(logLevel)
	if err != nil {
		log.Error("invalid log-level provided, defaulting to info")
		log.SetLevel(log.InfoLevel)
	} else {
		log.SetLevel(l)
	}

	time.Sleep(time.Second)

	//connect to the radars track port to recieve the track sentences
	radarAddr := sourceIP + ":29982"
	lc, err := net.Dial("tcp", radarAddr)
	if err != nil {
		log.WithField("RadarAddr", radarAddr).Fatal("unable to connect to radar")
	}
	r := bufio.NewReaderSize(lc, 2600) //max track packet size for 20 tracks
	echoPacket := make([]byte, 2600)
	//Continuously reads from connection
	for {
		_, err := r.Read(echoPacket)
		if err != nil {
			log.WithField("RadarAddr", radarAddr).Fatal("could not read radar packets")
		}
		trackTag := echoPacket[0:12]
		if string(trackTag) != "<tracktrack>" {
			log.WithField("Invalid track packet from %s", radarAddr)
		}
		echoPacketTrim := echoPacket[12:]

		// packet header is 28 bytes
		packetHeaderBytes := echoPacketTrim[0:28]
		// Active Track Data Blocks make up the rest of the packet
		// each data block is 128 bytes
		// there may be more than one Active Track Data Block in a packet
		packetDataBlocks := echoPacketTrim[28:]

		// nTracks is the second uint in the header portion of the packet
		// this means it will be the 4-8 bytes in the packet
		var nTracks uint32
		buf := bytes.NewReader(packetHeaderBytes[4:8])
		err = binary.Read(buf, binary.LittleEndian, &nTracks)
		if err != nil {
			log.Error("binary.Read failed:", err)
		}
		log.Debugf("nTracks in the header == %d\n", nTracks)
		c := 0
		// read in each Active Track Data Block (128 bytes)
		var startIndex int
		for i := 0; i < int(nTracks); i++ {
			var t echodyneTrack
			// read in the next 128 bytes
			activeTrackDataBlock := packetDataBlocks[startIndex : startIndex+128]
			ak := string(activeTrackDataBlock)
			fmt.Printf(ak)

			// increment the start index by 128
			startIndex += 128

			// TODO clean up this logic when we have time. shouldn't have to copy paste all of the binary.Read calls
			// read the ID
			buf = bytes.NewReader(activeTrackDataBlock[0:4])
			err = binary.Read(buf, binary.LittleEndian, &t.id)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the state
			buf = bytes.NewReader(activeTrackDataBlock[4:8])
			err = binary.Read(buf, binary.LittleEndian, &t.state)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the azest (Azimuth estimate?)
			buf = bytes.NewReader(activeTrackDataBlock[8:12])
			err = binary.Read(buf, binary.LittleEndian, &t.azestDegrees)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the elest (Elevation estimate?)
			buf = bytes.NewReader(activeTrackDataBlock[12:16])
			err = binary.Read(buf, binary.LittleEndian, &t.elestDegrees)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the rEst
			buf = bytes.NewReader(activeTrackDataBlock[16:20])
			err = binary.Read(buf, binary.LittleEndian, &t.restMeters)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the xest
			buf = bytes.NewReader(activeTrackDataBlock[20:24])
			err = binary.Read(buf, binary.LittleEndian, &t.xest)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the yest
			buf = bytes.NewReader(activeTrackDataBlock[24:28])
			err = binary.Read(buf, binary.LittleEndian, &t.yest)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the zest
			buf = bytes.NewReader(activeTrackDataBlock[28:32])
			err = binary.Read(buf, binary.LittleEndian, &t.zest)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the velxest
			buf = bytes.NewReader(activeTrackDataBlock[32:36])
			err = binary.Read(buf, binary.LittleEndian, &t.velxestMetersPerSecond)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the velyest
			buf = bytes.NewReader(activeTrackDataBlock[36:40])
			err = binary.Read(buf, binary.LittleEndian, &t.velyestMetersPerSecond)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}
			// read the velzest
			buf = bytes.NewReader(activeTrackDataBlock[40:44])
			err = binary.Read(buf, binary.LittleEndian, &t.velzestMetersPerSecond)
			if err != nil {
				log.Error("binary.Read failed:", err)
			}

			log.Infof("parsed a track from the track_data directory: %+v\n", t)
			// these are the output values, the converted lat, long, height of the track
			var lat, lon, height C.double

			// calculate the lat, long and height of the track
			C.radarXYZ2LatLonHeight(C.double(t.xest), C.double(t.yest), C.double(t.zest), C.double(bearing), C.double(pitch), C.double(lat0), C.double(lon0), C.double(alt0), &lat, &lon, &height)

			log.WithFields(log.Fields{
				"latitude":  float32(lat),
				"longitude": float32(lon),
				"height":    float32(height),
			}).Info("converted the X, Y, Z coordinates to Lat, Long, Height")

			// calculate the heading
			var heading C.double

			heading = C.CalculateHeading(C.double(t.velxestMetersPerSecond), C.double(t.velyestMetersPerSecond), C.double(t.velzestMetersPerSecond), C.double(bearing), C.double(pitch))
			log.WithField("heading", float32(heading)).Info("calculated the heading")

			var speed float64

			speed = math.Sqrt(float64(t.velxestMetersPerSecond)*float64(t.velxestMetersPerSecond) + float64(t.velyestMetersPerSecond)*float64(t.velyestMetersPerSecond) + float64(t.velzestMetersPerSecond)*float64(t.velzestMetersPerSecond))
			log.WithField("speed", speed).Info("calculated the speed")

			// TODO currently setting the update time to current time, in the local time zone - is this correct?
			currentTime := time.Now()

			for i,_ := range outputs {
				o := outputs[i]
				data := tracks.SRI_Track{
					SourceID:       sourceName,
					TrackID:        int16(t.id),
					Latitude:       float32(lat),
					Longitude:      float32(lon),
					Altitude:       float32(height),
					Velocity:       float32(speed),
					Heading:        float32(heading),
					ThreatLevel:    "unkown",
					TimeNow:        &currentTime,
					Classification: "Drone",
					Output:         o,
				}
				//find buffer name  of destination thats the same as outputs array
				for i,_ := range DestName {

					if DestName[i] == o {
								//write to channel coresponding to thesame Names
								DestChan[i] <- data
								break //to prevent a destination name from being searched endlessly
							}

						}
					}
				}
			}
			c++
			fmt.Printf("%s:%d", sourceName, c)
		}
	}
}

// // TODO finish status port connection
// func echoStatus(bearing, pitch, lat0, lon0, alt0 float32, souceName, sourceIP, logLevel string, DestName []string, DestChan []chan tracks.SRI_Track, scripts []string, wg *sync.WaitGroup) {
// 	// monitors the "status port" of the echodyne radar, if any error is sent it calls EchodyneLister() to re-start radar
// 	//also produces the heartbeat to visually see connection status in GUI, other than that stuff
// 	radarAddr := sourceIP + ":29979" //status port
// 	s, err := net.Dial("tcp", radarAddr)
// 	if err != nil {
// 		log.WithField("error connecting with echodyne radar %s on the status port", sourceIP)
// 	}
// 	list := net.Listener(s)

// 	r := bufio.NewReaderSize(s, 2600)
// 	echoPacket := make([]byte, 2600)
// 	//Continuously reads from connection
// 	for {
// 		_, err := r.Read(echoPacket)
// 		if err != nil {
// 			log.WithField("RadarAddr", radarAddr).Fatal("could not read radar packets")
// 		}
// 		trackTag := echoPacket[0:12]
// 		if string(trackTag) != "<syststatus>" {
// 			log.WithField("Invalid track packet from %s", radarAddr)
// 		}
// 		echoPacketTrim := echoPacket[12:]

// 		// packet header is 24 bytes
// 		packetHeaderBytes := echoPacketTrim[0:24]

// 		// each data block is 232 bytes
// 		packetDataBlocks := echoPacketTrim[24:]

// 		buf := bytes.NewReader(packetDataBlocks[24:28]
// 		err = binary.Read(buf, binary.LittleEndian, &status)
// 			if err != nil {
// 				log.Error("binary.Read failed:", err)
// 			}
// 			log.Debugf(" in the header == %d\n", )

// 			ok := 5
// 			// 5 is the uint32 of SWT which is the mode that should be activated by EchoListener function when scripts are run keep in mind all start up scripts need to be present in the config file
// 			if status != ok{
// 				go EchodyneListener(bearing, pitch, lat0, lon0, alt0, sourceName, sourceIP, logLevel, DestName, DestChan, outputs, scripts, &wg)
// 			}
// }
