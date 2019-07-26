package sightLogix

import (
	"http"
	"io/ioutil"
	"xml"

	log "github.com/sirupsen/logrus"
)

func SightLogix() {
	addr := SourceIP + "/cgi/metadata.cgi?template=html&Verbose=Yes&ObjectStatus=2&AlarmImage=0"
	conn, err := http.Get(addr)
	if err != nil {
		log.WithError("unable to connect to SightLogix HTTP server at %s", SourceIP)
	}
	buf := ioutil.ReadAll(conn.Body)
	xml.Unmarshal(buf)

}

//https://192.168.11.99/cgi/metadata.cgi?template=html&Verbose=Yes&ObjectStatus=2&AlarmImage=0
