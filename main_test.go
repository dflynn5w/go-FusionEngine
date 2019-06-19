package main


import (
	"encoding/xml"
	"os"
	"testing"


	"github.com/stretchr/testify/assert"
)


func TestSFEConfigStruct(t *testing.T){
    sfe := SFEConfig{
        Device: []Device{
                Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                   Outputs: []string{ 
                       "Witness 1",
                    },  
                   IP:  "127.0.0.1",      
                   Port: "29982",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                   Outputs: []string{ 
                    "Witness 1",
                 }, 
                   IP:  "127.0.0.1",      
                   Port: "29983",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29984",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29985",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                   Outputs: []string{ 
                    "Witness 1",
                 },
                   IP:  "127.0.0.1",      
                   Port: "29986",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29987",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29988",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29989",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29990",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29991",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29992",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29993",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29994",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29995",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,    
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29996",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29997",                
               },
               Device{
                   DeviceType: DeviceType{
                       Model:         "EchoGaurd",
                   },
                   Location:  Location{
                       Latitude:       47.7290411,
                       Longitude:      -122.14817,
                       Altitude:       1.0,
                       Bearing:        169,
                       Pitch:          0.0,
                   },
                 Outputs: []string{ 
                       "Witness 1",
                    }, 
                   IP:  "127.0.0.1",      
                   Port: "29998",                
               },
        },
        Destination: []Destination{
              Destination{
                    DestName:   "Witness 1",
                    DestType:   "Witness",
                    DestIP:     "127.0.0.1",
                    DestPort:   "10001",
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


