package commandBridge

import (
	"encoding/xml"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMarshalMeasurement(t *testing.T) {

	heading := Measurement{
		Units: "Degrees",
		Value: 25.44444,
	}

	b, err := xml.Marshal(heading)
	assert.Nil(t, err)

	outputFile, err := os.Create("test_output_measurement.xml")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)
}

func TestMarshalDeviceDetectionRecord(t *testing.T) {
	ddr := DeviceDetectionRecord{
		DeviceIdentification: DeviceIdentification{
			DeviceName:     "SSRS-1174.SSRP-1",
			DeviceCategory: "Sensor",
			DeviceType:     "WADS",
		},
		Target: Target{
			ID: "6849",
			TargetLocation: TargetLocation{
				LocationType: LocationType{
					GeodeticLocation: GeodeticLocation{
						Datum: "WGS84",
						Latitude: Measurement{
							Units: "Decimal Degrees",
							Value: 26.0446052516675,
						},
						Longitude: Measurement{
							Units: "Decimal Degrees",
							Value: -79.9701158023352,
						},
						Altitude: Altitude{
							Reference: "MSL",
							Measurement: Measurement{
								Units: "Meters",
								Value: 16.0,
							},
						},
					},
					EllipseUncertainty: EllipseUncertainty{
						Datum: "WGS84",
						MajorAxisLength_XY: Measurement{
							Units: "Meters",
							Value: 36.8132,
						},
						MinorAxisLength_XY: Measurement{
							Units: "Meters",
							Value: 8.6747,
						},
						MajorAxisAzimuth_XY: Measurement{
							Units: "Degrees",
							Value: 8.6266,
						},
					},
				},
			},
			Confidence: "High",
			Heading: Measurement{
				Units: "Degrees",
				Value: 106.324814,
			},
			Speed: Measurement{
				Units: "KmPerHour",
				Value: 15.851803,
			},
			UpdateTime: TimeZone{
				Zone:  "GMT",
				Value: time.Now(),
			},
			TargetParameters: []TargetParameter{
				{
					DataType: "Long",
					Name:     "Sensor ID",
					Value:    117401,
				},
				{
					DataType: "Long",
					Name:     "Start Time",
					Value:    1432652533607,
				},
				{
					DataType: "Long",
					Name:     "Timestamp",
					Value:    1432667473116,
				},
			},
		},
	}

	b, err := xml.Marshal(ddr)
	assert.Nil(t, err)

	outputFile, err := os.Create("test_output_device_detection_record.xml")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)
}

func TestMarshalGeodeticLocation(t *testing.T) {
	gl := GeodeticLocation{
		Datum: "WGS84",
		Latitude: Measurement{
			Units: "Decimal Degrees",
			Value: 26.0446052516675,
		},
		Longitude: Measurement{
			Units: "Decimal Degrees",
			Value: -79.9701158023352,
		},
		Altitude: Altitude{
			Reference: "MSL",
			Measurement: Measurement{
				Units: "Meters",
				Value: 16.0,
			},
		},
	}

	b, err := xml.Marshal(gl)
	assert.Nil(t, err)

	outputFile, err := os.Create("test_output_geodetic_location.xml")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)
}

func TestMarshalLocationType(t *testing.T) {
	loc := LocationType{
		GeodeticLocation: GeodeticLocation{
			Datum: "WGS84",
			Latitude: Measurement{
				Units: "Decimal Degrees",
				Value: 26.0446052516675,
			},
			Longitude: Measurement{
				Units: "Decimal Degrees",
				Value: -79.9701158023352,
			},
			Altitude: Altitude{
				Reference: "MSL",
				Measurement: Measurement{
					Units: "Meters",
					Value: 16.0,
				},
			},
		},
		EllipseUncertainty: EllipseUncertainty{
			Datum: "WGS84",
			MajorAxisLength_XY: Measurement{
				Units: "Meters",
				Value: 36.8132,
			},
			MinorAxisLength_XY: Measurement{
				Units: "Meters",
				Value: 8.6747,
			},
			MajorAxisAzimuth_XY: Measurement{
				Units: "Degrees",
				Value: 8.6266,
			},
		},
	}
	b, err := xml.Marshal(loc)
	assert.Nil(t, err)

	outputFile, err := os.Create("test_output_location_type.xml")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)

}

//Function  moved to other side of architecture
// func TestParseTime(t *testing.T) {s
// 	assert := assert.New(t)
// 	out, err := parseTime("140818", "143934.16*7B")

// 	assert.Nil(err)
// 	assert.Equal(out.Day(), 14)
// 	assert.Equal(out.Month(), time.August)
// 	assert.Equal(out.Year(), 2018)
// 	assert.Equal(out.Hour(), 14)
// 	assert.Equal(out.Minute(), 39)
// 	assert.Equal(out.Second(), 34)
// 	tzName, tzVal := out.Zone()
// 	assert.Equal("UTC", tzName)
// 	assert.Equal(0, tzVal)
// }
