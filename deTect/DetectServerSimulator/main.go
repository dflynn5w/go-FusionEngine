package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"time"

	term "github.com/nsf/termbox-go"
)

//JSON message variables
var lbHb, other, yun, mavic, phant, lbDJI, wfHb []byte

func main() {
	var serverIP, serverPort string

	flag.StringVar(&serverIP, "ServerIP", "127.0.0.1", "The flag -serverIP \"127.0.0.1\" sets the IP")
	flag.StringVar(&serverPort, "ServerPort", "12345", "The flag -serverPort \"12345\" sets the port")
	flag.Parse()

	addr := serverIP + ":" + serverPort
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Println("Unable to Create listener on ", addr)
	}

	cons := make(chan net.Conn)

	jsonChan := make(chan *[]byte)
	// this function runs in a separate goroutine, so that we are always listening for a connection
	go acceptConnection(listener, cons)
	// this function runs in a separate goroutine, so that we are always listening for a key stroke
	go keyStrokeListener(jsonChan)
	go updateTime()
	//Loop writing heartbeats and messages to client
	for {
		select {
		case x, ok := <-cons:
			if ok {
				//go write messages to this connection
				go runConn(x, jsonChan)
			} else {
				fmt.Println("Channel closed!")
			}
		default:
			time.Sleep(time.Second)

		}

	}
}

func acceptConnection(listener net.Listener, cons chan net.Conn) {
	for {
		conn, err := listener.Accept()
		if err == nil {
			cons <- conn
		}
	}
}

func reset() {
	term.Sync()
}

//TODO figure out exactly how this works and write one that doesnt take over the command line
func keyStrokeListener(jsonChan chan *[]byte) {
	/*sets up the listener for keystrokes*/
	err := term.Init()
	if err != nil {
		panic(err)
	}
	defer term.Close()
	fmt.Println("Waiting for client to connect")
keyPressListenerLoop:
	for {
		switch ev := term.PollEvent(); ev.Type {
		case term.EventKey:
			switch ev.Key {
			case term.KeyEsc:
				break keyPressListenerLoop
			case term.KeyF1:
				reset()
				jsonChan <- &lbDJI
				fmt.Println("LightBridge detection sent")
			case term.KeyF2:
				reset()
				jsonChan <- &phant
				fmt.Println("Phantom 3 detection sent")
			case term.KeyF3:
				reset()
				jsonChan <- &mavic
				fmt.Println("Mavic detection sent")
			case term.KeyF4:
				reset()
				jsonChan <- &yun
				fmt.Println("Yuneec detection sent")
			case term.KeyF5:
				reset()
				jsonChan <- &other
				fmt.Println("Unkown drone detection sent")
			default:
				/*we only want to read a single character or one key pressed event*/
				reset()
				fmt.Println("not a valid button to send a detection ", ev.Ch)

			}
		case term.EventError:
			panic(ev.Err)
		}
	}
}

func runConn(x net.Conn, jsonChan chan *[]byte) {
	fmt.Println("This is the De-tect server simulator")
	fmt.Println("It sends a heartbeat of from both the LightBridge Database and Wifi Drone database every second")
	fmt.Println("Additionally Drone detections can be sent by pressing keys!!!")
	fmt.Println("Pressing \"F1\" Will send a LightBridge DJI Drone detection.")
	fmt.Println("Pressing \"F2\" will send a Phantom 3 Wifi drone detection")
	fmt.Println("Pressing \"F3\" will send a Mavic Wifi Drone Detection")
	fmt.Println("Pressing \"F4\" will send a Yuneec Wifi Drone Detection")
	fmt.Println("Pressing \"F5\" will send an Unrecognized Wifi Drone")
	fmt.Println("Pressing \"Esc\" key followed by ctrl+c will exit the simulator")

	for {
		select {
		case m, ok := <-jsonChan:
			if ok {
				msg := *m
				x.Write(msg)
			} else {
				fmt.Println("Keystroke channel closed!")
			}
		default:
			x.Write(lbHb)
			x.Write(wfHb)
			time.Sleep(time.Second)
		}
	}
}

type deTectMsg struct {
	Id            string    `json:"id,omitempty"`
	MessageType   string    `json:"messageType,omitempty"`
	MessageSource string    `json:"messageSource,omitempty"`
	Session       session   `json:"session"`
	Detection     Detection `json:"detection,omitempty"`
}

type deTectHB struct {
	Id            string  `json:"id,omitempty"`
	MessageType   string  `json:"messageType,omitempty"`
	MessageSource string  `json:"messageSource,omitempty"`
	Session       session `json:"session"`
}
type session struct {
	StartDate time.Time `json:"startDate,omitempty"`
	EndDate   time.Time `json:"endDate,omitempty"`
	Date      time.Time `json:"date,omitempty"`
}

type Detection struct {
	Channel   string    `json:"channel,omitempty"`
	Bw        int       `json:"bw,omitempty"`
	Power     float32   `json:"power,omitempty"`
	Device    string    `json:"device,omitempty"`
	StartDate time.Time `json:"startDate,omitempty"`
	EndDate   time.Time `json:"endDate,omitempty"`
	Ssid      string    `json:"ssid,omitempty"`
	Bssid     string    `json:"bssid,omitempty"`
	Date      time.Time `json:"date,omitempty"`
}

//TODO have a function update the heartbeat and message times once per second
func updateTime() {
	for {
		t := time.Now()
		t.Format("2006-01-02 15:04:05")
		phantomMarsh(t)
		mavMarsh(t)
		otherMarsh(t)
		yunMarsh(t)
		djiMarsh(t)
		wfHbMarsh(t)
		lbHbMarsh(t)
		time.Sleep(time.Second)
	}
}

func phantomMarsh(t time.Time) {
	p := deTectMsg{
		Id:            "Phantom3",
		MessageType:   "Detection",
		MessageSource: "WF",
		Detection: Detection{
			Channel: "2406",
			Ssid:    "PHANTOM3_XXXX",
			Bssid:   "XX:XX:XX:XX:XX:XX",
			Power:   -72,
			Date:    t,
		},
	}
	phant, _ = json.Marshal(p)

}

func mavMarsh(t time.Time) {
	p := deTectMsg{
		Id:            "Mavic Pro",
		MessageType:   "Detection",
		MessageSource: "WF",
		Detection: Detection{
			Channel: "2406",
			Ssid:    "PHANTOM3_XXXX",
			Bssid:   "XX:XX:XX:XX:XX:XX",
			Power:   -70,
			Date:    t,
		},
	}
	mavic, _ = json.Marshal(p)

}
func yunMarsh(t time.Time) {
	p := deTectMsg{
		Id:            "Yuneec",
		MessageType:   "Detection",
		MessageSource: "WF",
		Detection: Detection{
			Channel: "2406",
			Ssid:    "Yuneec_XXXX",
			Bssid:   "XX:XX:XX:XX:XX:XX",
			Power:   -74,
			Date:    t,
		},
	}
	yun, _ = json.Marshal(p)

}
func otherMarsh(t time.Time) {
	p := deTectMsg{
		Id:            "BongRipper69",
		MessageType:   "Detection",
		MessageSource: "WF",
		Detection: Detection{
			Channel: "2406",
			Ssid:    "BongRipper420",
			Bssid:   "XX:XX:XX:XX:XX:XX",
			Power:   -72,
			Date:    t,
		},
	}
	other, _ = json.Marshal(p)

}
func djiMarsh(t time.Time) {
	s := t.Add(-10 * time.Minute)
	d := deTectMsg{
		Id:            "DWF29_2G",
		MessageType:   "Detection",
		MessageSource: "LB",
		Detection: Detection{
			Channel:   "2406",
			Bw:        10,
			Power:     -72.5,
			Device:    "DJI",
			StartDate: s,
			EndDate:   t,
		},
	}
	lbDJI, _ = json.Marshal(d)
}

func wfHbMarsh(t time.Time) {
	w := deTectHB{
		Id:            "DWRF29_2g",
		MessageSource: "WF",
		Session: session{
			Date: t,
		},
	}
	wfHb, _ = json.Marshal(w)
}
func lbHbMarsh(t time.Time) {
	s := t.Add(-10 * time.Minute)
	l := deTectHB{
		Id:            "DWRF31_2G",
		MessageSource: "WF",
		Session: session{
			StartDate: s,
			EndDate:   t,
		},
	}
	lbHb, _ = json.Marshal(l)
}
