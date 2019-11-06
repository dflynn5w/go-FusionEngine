package deTect

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/testify/assert"
)

func TestDeMarshalhbLB(t *testing.T) {
	y := time.Now().Format("2006-01-02 15:04:05")

	d := deTectMsg{
		Id:            "DWRF29_2g",
		MessageType:   "HeartBeat",
		MessageSource: "LB",
		Session: session{
			StartDate: y,
			EndDate:   y,
		},
	}
	b, err := json.Marshal(d)
	assert.Nil(t, err)

	outputFile, err := os.Create("test.json")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)

}
func TestDeMarshaldetectionWF(t *testing.T) {
	y := time.Now().Format("2006-01-02 15:04:05")

	d := deTectMsg{
		Id:            "Phantom3",
		MessageType:   "Detection",
		MessageSource: "WF",
		Detection: Detection{
			Channel: "2406",
			Ssid:    "Phantom3_XX:XX",
			Bssid:   "XX:XX:XX:XX:XX:XX",
			Power:   -72.5,
			Date:    y,
		},
	}
	b, err := json.Marshal(d)
	assert.Nil(t, err)

	outputFile, err := os.Create("test.json")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)

}
