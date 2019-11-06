package deTect

import(
    "fmt"
    "net"
    "encoding/json"
    "bytes"
)

func OpenConnection(sourceName string, sourceIP string, sourcePort string, outputs []string, AlarmChan []chan tracks.Alarm, &wg *sync.WaitGroup){

	addr := sourceIP+sourcePort

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.WithError(err).WithField("SourceAddress:", addr).Fatal("unable to connect to source:",sourceName)
	}

	detectPac := make([]byte, 1024)

	for {
		_, err := conn.Read(detectPac)
		if err != nil {
			log.WithError(err).Debug("unable to read from source:",sourceName)
		}

		detectPac = bytes.ReplaceAll(detectPac, []byte("\x00"), []byte(""))

		var d deTectMsg
		
		err = json.Unmarshal(detectPac, &d)
		if err != nil {
			log.WithError(err).Debug("unable to marshal JSON:",string(detectPac))
		}
		var m tracks.Alarm
		switch d.MessageType{
		case "Detection":
			if d.MessageSource == "LB"{
				t := tracks.Alarm{
					SourceName: d.Id,
					AlarmID: 50,
				}
				AlarmChan <- t
			}
			if d.MesageSource == "WF"{
				id := wiFi(d)
				r := tracks.Alarm{
					SourceName: d.MessageSource,
					AlarmID: id,
				}
				AlarmChan <- r
			}
		default "HeartBeat":
			log.Debug("HeartBeat Recieved from:",sourceName," @ "time.Now())	
		}
		

		
	}



}



//parses Wifi Drone detections returns int coreseponding to the alarm
func wiFi(d tracks.Alarm){
	switch d.Id:
case "Phatntom3":
	id := 51
case "Mavic":
	id := 52
case "Yuneec":
	id := 53
default:
	id := 54
}
