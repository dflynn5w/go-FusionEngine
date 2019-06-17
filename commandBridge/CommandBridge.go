package commandBridge

import (
	"net"
	"time"
	"encoding/xml"
	"sync"

    
	log "github.com/sirupsen/logrus"
)

func StartCB(destAddr, destName, logLevel string, Dest interface{}, wg *sync.WaitGroup){
    l, err := log.ParseLevel(logLevel)
	if err != nil {
		log.Error("invalid log-level provided, defaulting to info")
		log.SetLevel(log.InfoLevel)
	} else {
		log.SetLevel(l)
	}
	DestList := Dest.(Destinations)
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

	
	//TODO should identifying the destination channel that this thread needs to read from
	conn := <-outputConnections
	for i := range DestList.destinationChan{
		if DestList.destinationChan[i].Name == destName{
			channel := DestList.destinationChan[i].Channel
			name := DestList.destinationChan[i].Name
			var	DefaultMajorAxisLength float32 
			var	DefaultMinorAxisLength float32 
			var	DefaultMajorAxisAzimuth float32

		for {
			line, ok := <- channel
			if !ok {
				log.WithField("unable to read from Channel %s", name)
			}
			lat := Measurement{
				Units: "DecimalDegrees",
				Value:	line.Latitude,
			}
			long := Measurement{
				Units: "DecimalDegrees",
				Value: line.Latitude,
			}
			speed := line.Velocity*3.6

			heading := line.Heading

			deviceName := line.DeviceID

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
							DeviceName:     deviceName,
							DeviceCategory: "Sensor",
							DeviceType:     "WADS",
						},
						Target{
							ID: string(line.TargetID),
							TargetLocation: TargetLocation{
								LocationType: LocationType{
									GeodeticLocation: GeodeticLocation{
										Datum:      "WGS84",
										Latitude:  lat,
										Longitude: long,
									},
									EllipseUncertainty: EllipseUncertainty{
										Datum:  "WGS84",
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
			if err != nil{
				log.WithError(err).WithField("unable to send channel reader and witness connection to marshalling function from %s", outputAddr)
			}
		}
	
	
	}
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