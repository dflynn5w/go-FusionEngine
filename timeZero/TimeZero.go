package timeZero

import (
	"bytes"
	"encoding/csv"
	"net"
	"strconv"
	"strings"
	"time"
	"sync"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

//Destinations holds the array of Destinations to be searched thorough to dynamically assign locations to different buffers
type Destinations struct {
	destinationChan []destinationChan
}

type destinationChan struct {
	Name  		  string
	Channel 	  chan 		 SRI_Track

} 

type SRI_Track struct{
	DeviceID		string
	TrackID			int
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
type Measurement struct {
	Units string  `xml:"Units,attr"`
	Value float32 `xml:",chardata"`
}

func TZConn(logLevel, deviceIP, devicePort string, outputs []string, DestList interface{}, wg *sync.WaitGroup) {
	l, err := log.ParseLevel(logLevel)
	if err != nil {
		log.Error("invalid log-level provided, defaulting to info")
		log.SetLevel(log.InfoLevel)
	} else {
		log.SetLevel(l)
	}
	//set up listener and buffer, read from buffer and call timeZeroParse
	inputAddr := deviceIP + ":" + devicePort
	udpAddress, err := net.ResolveUDPAddr("udp", inputAddr)
	if err != nil {
		log.WithError(err).Fatal("unable to resolve UDP address")
	}
	inputConn, err := udpListener(udpAddress, wg)
		if err != nil {
			log.WithError(err).WithField("inputAddress", inputAddr).Fatal("unable to create listener at input address")
		}
	if inputConn != nil{
		timeZeroParse(inputConn , DestList, outputs)
	}
	
}

func timeZeroParse(inputConn *net.UDPConn, Dest interface{}, outputs []string) {
	//parses TLLX messages and call output function to marshal and send
	//Read from UDP into buffer
	message := make([]byte, 32800)

	DestList := Dest.(Destinations)

	n, _, err := inputConn.ReadFromUDP(message)
	if err != nil {
		log.WithError(err).Debug("unable to read from input connection")
	}
	// trim any leading/trailing null characters
	message = bytes.Trim(message, "\x00")
	log.WithField("nBytes", n).Debug("read message")
	if n > 0 {
		// parse the incoming message
		input := string(message)		
		
		tllxSentences := strings.Split(input, "$PMX")
		
		for _, sentence := range tllxSentences {
				if sentence == "" || !strings.Contains(sentence, "TLLX") {
					log.WithField("sentence", sentence).Debug("skipping sentence")
					continue
				}	
				// Example TLLX sentence:
				// $PMXS,TLLX,006,2819.5423,N,08041.2505,W,0.3,26.1,01,T,140818,143926.05*4F	
				log.WithField("sentence", sentence).Debug("parsing TLLX sentence")
				reader := csv.NewReader(strings.NewReader(sentence))
				line, err := reader.Read()
				if err != nil {
					return 
				}	
				log.WithField("csvLine", line).Debug("read the csv input")	
				if len(line) < 13 {
					reason := "read incomplete TLLX sentence"
					log.WithField("sentence", sentence).Info(reason)
					return 
				}
				lat, err := convertLatitude(line[3], line[4])
				if err != nil {
					return 
				}	
				long, err := convertLongitude(line[5], line[6])
				if err != nil {
					return 
				}	
				speed, err := convertKnotsToKmh(line[7])
				if err != nil {
					return
				}	
				h, err := strconv.ParseFloat(line[8], 32)
				if err != nil {
					return 
				}
				heading := float32(h)	
				deviceName := line[9] 	
				///confidence, err := convertTargetStatusToConfidence(line[10])	//removed for further evaluation on how this should be calculated
				if err != nil {
					return 
				}	
				messageTime, err := parseTime(line[11], line[12])
				if err != nil {
					return 
				}


				for i := range outputs {
					o := outputs[i] 
    			    data  := SRI_Track{
    			            DeviceID:         deviceName,
				            Latitude:         lat,
							Longitude:        long,
							Altitude:         0.0,
				            Velocity:         speed,
				            Heading:          heading,
							ThreatLevel:     "unkown",
							TimeNow:		 messageTime,
    			        	Classification:  "Boat",
    			            output:           o,                 
    			    }
					//find buffer name  of destination thats the same as outputs array
					for i := range DestList.destinationChan{
						
						if DestList.destinationChan[i].Name == o {
							//write tllx to channel
							DestList.destinationChan[i].Channel <- data
							break //to prevent a destination name from being searched endlessly
						}
						
					}
				
			}


		}
	}
}


//sets up UDP listener
func udpListener(udpAddress *net.UDPAddr, wg *sync.WaitGroup)(*net.UDPConn, error ){
	inputConn, err:= net.ListenUDP("udp", udpAddress)
	if err != nil {
		{
			for i := 0; i < 10; i++ {
				time.Sleep(1 * time.Second)
				inputConn, err = net.ListenUDP("udp", udpAddress)
				if err == nil {
					break
				}
			}
		}
		if inputConn == nil {
			defer wg.Done()
			return nil, errors.Errorf("unable to connect to input address %s",  udpAddress)
		}
	}
	log.WithField("inputAddr", udpAddress).Info("listening for input messages over UDP")
	return inputConn, nil
}

//converts lattitude value from ddmm.mmmm fo decimal degrees
func convertLatitude(value, direction string) (float32, error) {

	if len(value) < 3 {
		return 0, errors.Errorf("invalid latitude value %s", value)
	}
	degStr := value[:2]
	decimalMinStr := value[2:]

	degrees, err := strconv.Atoi(degStr)
	if err != nil {
		return 0, errors.Wrap(err, "unable to read degrees as an int")
	}

	decimalMinutes, err := strconv.ParseFloat(decimalMinStr, 32)
	if err != nil {
		return 0, errors.Wrap(err, "unable to read minutes as float")
	}

	convertedMins := decimalMinutes / 60

	decimalDegrees := float64(degrees) + convertedMins

	if direction == "S" {
		decimalDegrees = -decimalDegrees
	}
	return float32(decimalDegrees), nil

}

//converts longitude from ddmm.mmmm to decimal degrees
func convertLongitude(value, direction string) (float32, error) {

	if len(value) < 4 {
		return 0, errors.Errorf("invalid longitude value %s", value)
	}
	degStr := value[:3]
	decimalMinStr := value[3:]

	degrees, err := strconv.Atoi(degStr)
	if err != nil {
		return 0, errors.Wrap(err, "unable to read degrees as an int")
	}

	decimalMinutes, err := strconv.ParseFloat(decimalMinStr, 32)
	if err != nil {
		return 0, errors.Wrap(err, "unable to read minutes as float")
	}

	convertedMins := decimalMinutes / 60

	decimalDegrees := float64(degrees) + convertedMins

	if direction == "W" {
		decimalDegrees = -decimalDegrees
	}
	return float32(decimalDegrees),nil

}

func convertKnotsToKmh(knots string) (float32, error) {
	// TODO filter based on speed
	k, err := strconv.ParseFloat(knots, 32)
	if err != nil {
		return 0, errors.Wrapf(err, "unable to parse knots value %s as a float", knots)
	}

	return float32(k) , nil
}

//TODO seems like I could come up with something smarter than this
func convertTargetStatusToConfidence(incoming string) (string, error) {
	if incoming == "T" {
		return "High", nil
	}
	return "", errors.Errorf("unexpected confidence value '%s' in the TLLX string", incoming)
}

func parseTime(date, origTime string) (*time.Time, error) {
	// date is ddmmyy
	// time is hhmmss.ss*hh where "*hh" is a checksum that can be discarded
	if len(origTime) < 6 {
		return nil, errors.Errorf("invalid time string %s", origTime)
	}

	trimmed := origTime[:6]
	log.WithFields(log.Fields{
		"date":              date,
		"originalTimeValue": origTime,
		"trimmedTimeValue":  trimmed,
	}).Trace("parsing time")
	parsed, err := time.Parse("020106T150405", date+"T"+trimmed)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
