package witness

import (
	"encoding/xml"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMarshalMeasurment(t *testing.T) {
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

func TestMarshalDeviceIdentification(t *testing.T) {
	ddi := DeviceIdentification{
		DeviceName:     "Echodyne Radar",
		DeviceCategory: "Sensor",
		DeviceType:     "Echogaurd",
		SerialNumber:   "0000-00000",
		Base:           "1",
		Sector:         "Sector 1",
	}

	b, err := xml.Marshal(ddi)
	assert.Nil(t, err)

	outputFile, err := os.Create("test_DeviceIdentification.xml")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)
}

func TestMarshalSpeed(t *testing.T) {
	Speed := Measurement{
		Units: "MetersPerSecond",
		Value: 2.0,
	}

	b, err := xml.Marshal(Speed)
	assert.Nil(t, err)

	outputFile, err := os.Create("test_speed.xml")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)

}

func TestDeviceDetectionReport(t *testing.T) {
	ddr := DeviceDetectionReport{
		SecurityClassification: "Unknown",
		DeviceDetectionRecord: DeviceDetectionRecord{

			DeviceIdentification: DeviceIdentification{
				DeviceName:     "Echodyne Radar",
				DeviceCategory: "Sensor",
				DeviceType:     "Echogaurd",
				SerialNumber:   "0000-00000",
				Base:           "1",
				Sector:         "Sector 1",
			},
			Target: []Target{
				{
					ID: 45,
					UpdateTime: UpdateTime{
						Zone: "GMT",
						Time: time.Now(),
					},
					TargetLocation: TargetLocation{
						LocationType: LocationType{
							GeodeticLocation: GeodeticLocation{
								Latitude: Measurement{
									Units: "Decimal Degrees",
									Value: 12.484632,
								},
								Longitude: Measurement{
									Units: "Decimal Degrees",
									Value: -115.158454,
								},
								Altitude: Altitude{
									Xs:        "AltitudeType",
									Reference: "MSL",
									Measurement: Measurement{
										Units: "Units",
										Value: 5,
									},
								},
							},
						},
					},
				},
			},
		}}
	b, err := xml.Marshal(ddr)
	assert.Nil(t, err)

	outputFile, err := os.Create("test_DeviceIdentification.xml")
	assert.Nil(t, err)

	_, err = outputFile.Write(b)
	assert.Nil(t, err)
}
