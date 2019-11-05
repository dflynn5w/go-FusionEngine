package commandBridge

import (
	"encoding/xml"
	"fmt"
	"net"
	"sync"
	"time"

	"go-SRIfusionEngine/tracks"

	log "github.com/sirupsen/logrus"
)

func StartCB(destAddr, destName, logLevel string, DestName []string, DestChan []chan tracks.SRI_Track, wg *sync.WaitGroup) {
	l, err := log.ParseLevel(logLevel)
	if err != nil {
		log.Error("invalid log-level provided, defaulting to info")
		log.SetLevel(log.InfoLevel)
	} else {
		log.SetLevel(l)
	}

	//listen for command bridge, called by configReader, opens new channel to write to command bridge
	// listen for new a connection from the Command Bridge
	outputAddr := destAddr
	outputListener, err := net.Listen("tcp", outputAddr)
	if err != nil {
		log.WithError(err).WithField("outputAddress", outputAddr).Fatal("unable to create listener at output address")
	}
	defer outputListener.Close()

	outputConnections := make(chan net.Conn)

	// this function runs in a separate goroutine, so that we are always listening for Command Bridge to connect
	go acceptOutputConnection(outputListener, outputConnections)
	//initialize counter for GUI
	c := 0
	//TODO fix this, ony ever get one connection of command bridge, need to put in for loop as a case ON LINE 49
	conn := <-outputConnections
	for i := range DestName {
		if DestName[i] == destName {
			channel := DestChan[i]
			name := DestName[i]
			var DefaultMajorAxisLength float32
			var DefaultMinorAxisLength float32
			var DefaultMajorAxisAzimuth float32
			for {
				line, ok := <-channel
				if !ok {
					log.WithField("unable to read from Channel %s", name)
				}
				lat := Measurement{
					Units: "DecimalDegrees",
					Value: line.Latitude,
				}
				long := Measurement{
					Units: "DecimalDegrees",
					Value: line.Latitude,
				}
				speed := line.Velocity * 3.6

				heading := line.Heading

				messageTime := line.TimeNow

				targetParams := []TargetParameter{
					{
						DataType: "Long",
						Name:     "StartTime",
						Value:    0,
					},
					{
						DataType: "Long",
						Name:     "Timestamp",
						Value:    time.Now().Nanosecond() / 1000,
					},
				}

				t := DeviceDetectionRecord{
					DeviceIdentification{
						DeviceName:     line.SourceID,
						DeviceCategory: "Sensor",
						DeviceType:     "WADS",
					},
					Target{
						ID: "0000",
						TargetLocation: TargetLocation{
							LocationType: LocationType{
								GeodeticLocation: GeodeticLocation{
									Datum:     "WGS84",
									Latitude:  lat,
									Longitude: long,
								},
								EllipseUncertainty: EllipseUncertainty{
									Datum: "WGS84",
									MajorAxisLength_XY: Measurement{
										Units: "Meters",
										Value: DefaultMajorAxisLength,
									},
									MinorAxisLength_XY: Measurement{
										Units: "Meters",
										Value: DefaultMinorAxisLength,
									},
									MajorAxisAzimuth_XY: Measurement{
										Units: "Meters",
										Value: DefaultMajorAxisAzimuth,
									},
								},
							},
						},
						Speed: Measurement{
							Units: "KmPerHour",
							Value: speed,
						},
						Heading: Measurement{
							Units: "Degrees",
							Value: heading,
						},
						Confidence: "High",
						UpdateTime: TimeZone{
							Zone:  "GMT",
							Value: *messageTime,
						},
						TargetParameters: targetParams,
					},
				}

				b, err := xml.Marshal(t)
				if err != nil {
					log.WithError(err).Error("error marshaling DDR record")
					continue
				}
				// append a new line to the message before sending
				b = append(b, "\n"...)
				_, err = conn.Write(b)
				if err != nil {
					log.WithError(err).Error("error writing to output connection")
					continue
				}
			}
			if err != nil {
				log.WithError(err).WithField("unable to send channel reader and witness connection to marshalling function from %s", outputAddr)
			}
		}
		//Prints the device name with the number of Packets sent to command Bridge
		fmt.Printf("%s:%d", destName, c)
		c++
	}

	//If connection closes the wait group gets returned to main
	defer wg.Done()
}

// accepts new connections from Command Bridge and sends them over the provided channel
func acceptOutputConnection(outputListener net.Listener, outputConnections chan net.Conn) {
	for {
		conn, err := outputListener.Accept()
		if err == nil {
			outputConnections <- conn
		}
	}
}
