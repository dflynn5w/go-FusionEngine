package main

import (
	"encoding/xml"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSFEConfigStruct(t *testing.T) {
	sfe := SFEConfig{
		Source: []Source{
			Source{
				SourceName: "Echodyne 1",
				SourceType: SourceType{
					Model: "EchoGaurd",
				},
				Location: Location{
					Latitude:  47.7290411,
					Longitude: -122.14817,
					Altitude:  1.0,
					Bearing:   169,
					Pitch:     0.0,
				},
				Outputs: []string{
					"Witness 1",
				},
				IP:   "127.0.0.1",
				Port: "29982",
			},
			Source{
				SourceName: "Echodyne 2",
				SourceType: SourceType{
					Model: "EchoGaurd",
				},
				Location: Location{
					Latitude:  47.7290411,
					Longitude: -122.14817,
					Altitude:  1.0,
					Bearing:   169,
					Pitch:     0.0,
				},
				Outputs: []string{
					"Witness 1",
				},
				IP:   "127.0.0.1",
				Port: "29983",
			},
		},
		Destination: []Destination{
			Destination{
				DestName: "Witness 1",
				DestType: "Witness",
				DestIP:   "127.0.0.1",
				DestPort: "10001",
			},
		},
	}

	b, err := xml.Marshal(sfe)
	assert.Nil(t, err)

	outputFile, err := os.Create("config.xml")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)
}

func TestinputChanArr(t *testing.T) {
	out1 := Outputs{
		Name: "WitnessAlarm",
		Type: "Alarm",
	}
	out2 := Outputs{
		Name: "WitnessTracks",
		Type: "Track",
	}
	out3 := []Outputs{
		Outputs{
			Name: "WitnessAlarm",
			Type: "Alarm",
		},
		Outputs{
			Name: "WitnessTrack",
			Type: "Track",
		},
	}
	//Pass outputs to inputChanArr, do something with the return values
}
