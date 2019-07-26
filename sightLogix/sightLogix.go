package sightLogix
mport (
	"fmt"
	"net"
	"xml"
	"http"


	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

func SightLogix(){
	addr := SourceIP+ ""
	conn, err := net.Dial("tcp", addr)
	
}

//https://192.168.11.99/cgi/metadata.cgi?template=html&Verbose=Yes&ObjectStatus=2&AlarmImage=0