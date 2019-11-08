package witness

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"net"
	"sync"
	"time"

	"go-SRIfusionEngine/tracks"

	log "github.com/sirupsen/logrus"
)

func WitnessConn(destAddr string, destName string, logLevel string, DestName []string, DestChan []chan tracks.SRI_Track, wg *sync.WaitGroup) {
	// called by ConfigReader

	l, err := log.ParseLevel(logLevel)
	if err != nil {
		log.Error("invalid log-level provided, defaulting to info")
		log.SetLevel(log.InfoLevel)
	} else {
		log.SetLevel(l)
	}
	// listen for new a connection from Witness
	outputListener, err := net.Listen("tcp", destAddr)
	if err != nil {
		log.WithError(err).WithField("outputAddress", destAddr).Fatal("unable to create listener at output address")
	}

	defer outputListener.Close()

	outputChan := make(chan net.Conn)

	go outputConnections(outputListener, outputChan)
	//initialize counter
	c := 0
	conn := <-outputChan
	//TODO should identifying the destination channel be in, is nesting for loops in infinite for loops a bad idea????
	for i := range DestName {
		if DestName[i] == destName {
			channel := DestChan[i]

			time := time.Now().Format("2006-01-02T15:04:05.000")
			for {
				line, ok := <-channel
				if !ok {
					log.WithField("unable to read from Channel %s", DestName[i])
				}
				t := DeviceDetectionReport{
					// TODO evaluate the hard-coded values here
					// do they make sense for the Echodyne demo? I just copied these from the sample XML that I had
					SecurityClassification: "Unclassified",
					DeviceDetectionRecord: DeviceDetectionRecord{
						DeviceIdentification: DeviceIdentification{
							DeviceName:     line.SourceID,
							DeviceCategory: DeviceCategorySensor,
							DeviceType:     "STS-1400 Radar",
							SerialNumber:   "0703-0000",
							Base:           "0",
							Sector:         "Sector 1",
						},
						// For now, we're making a single DeviceDetectionReport, with a single Target for each track that we read in
						Target: []Target{
							{
								ID:             int(line.TrackID),
								Classification: "Aeroplane",
								Confidence:     "High",
								Heading: Measurement{
									Units: "Degrees",
									Value: line.Heading,
								},
								Speed: Measurement{
									Units: "MetersPerSecond",
									Value: line.Velocity,
								},
								Description: "unknown", // TODO this hard-coded value seems like it may need to be changed for the demo
								UpdateTime: UpdateTime{
									Zone: "PDT",
									Time: time,
								},
								TargetLocation: TargetLocation{
									LocationType: LocationType{
										GeodecticLocation: GeodecticLocation{
											Datum: DatumWGS84,
											Latitude: Measurement{
												Units: "Decimal Degrees",
												Value: line.Latitude,
											},
											Longitude: Measurement{
												Units: "Decimal Degrees",
												Value: line.Longitude,
											},
											Altitude: Altitude{
												Reference: "MSL",
												Measurement: Measurement{
													Units: "Meters", // TODO confirm that this is in meters - output from the C converter function
													Value: line.Altitude,
												},
											},
										},
									},
								},
							},
						},
					},
				}
				ddrBytes, err := xml.Marshal(t)
				if err != nil {
					log.WithError(err).Error("error marshaling Device Detection Record")
					continue
				}
				ddrBytes = append(ddrBytes, []byte("\r\n")...)
				_, err = conn.Write(ddrBytes)
				if err != nil {
					log.WithError(err).Error("error writing to output connection")
					continue
				}
			}

		}
		//print the destination name and the number of packets sent
		fmt.Printf("%s:%d", destName, c)
		c++
	}

	defer conn.Close()
	//If connection closes the wait group gets returned to main
	defer wg.Done()
}

func outputConnections(outputListener net.Listener, outputConn chan net.Conn) {
	for {
		conn, err := outputListener.Accept()
		if err == nil {
			outputConn <- conn
		}
	}
}

func AlarmConn(destAddr string, logLevel string, AlarmChan chan tracks.Alarm, wg *sync.WaitGroup) {
	witCon, err := net.Dial("tcp", destAddr)
	if err != nil {
		fmt.Println("Unable to connect to Witness ICD plugin", err)
	}
	//This is the header for the HeartBeat
	header := []byte{65, 65, 53, 53, 1, 1, 0, 0, 0, 0}

	var i int
	for {
		select {
		case alarm, ok := <-AlarmChan:
			if ok {
				trigId := alarm.AlarmID
				sndId := alarm.SourceName

				u := time.Now()
				p := u.Format("2006-01-02T15:04:05-07:00")

				m := ExternalTriggerCommand{
					MsgTimeStamp: p,
					MsgId:        i,
					TriggerId:    trigId,
					Enable:       true,
					Timeout:      10, //This is configured in witness
					Xmlns:        "ICDNAV001-ExternalTriggerCommand",
					Sender: Sender{ //TODO These should not be hard coded
						SenderId:       sndId,
						NetworkAddress: "127.0.0.1",
						NetworkPort:    "10000",
					},
				}
				msg, err := xml.Marshal(m)
				if err != nil {
					fmt.Println("unable to marshal alarm message", err)
				}
				bytesMsg := []byte(msg)

				//Make header for the outgoing message
				//Length of message
				mlen := len(bytesMsg)
				umlen := uint32(mlen)

				var mHead []byte
				mHead = []byte{65, 65, 53, 53, 1, 0}

				buf := new(bytes.Buffer)

				_, err = buf.Write(mHead)
				if err != nil {
					fmt.Println("error writing message length to message buffer", err)
				}

				err = binary.Write(buf, binary.LittleEndian, umlen)
				if err != nil {
					fmt.Println("binary write error ", err)
				}
				//write the byte array message to message buffer
				_, err = buf.Write(bytesMsg)
				if err != nil {
					fmt.Println("error writing message to message buffer", err)
				}
				//get bytes out of buffer
				binMess := buf.Bytes()
				//Write the header and message to Witness
				_, err = witCon.Write(binMess)
				if err != nil {
					fmt.Println("Error writing to witness socket", err)
				}
				i++

				_, err = witCon.Write(header)
				if err != nil {
					fmt.Println("error writing header to witness after trigger write", err)
				}

				time.Sleep(1 * time.Second)
			}

		default:
			_, err := witCon.Write(header)
			if err != nil {
				fmt.Println("error writing header to witness", err)
			}

			time.Sleep(1 * time.Second)

		}

	}
}
