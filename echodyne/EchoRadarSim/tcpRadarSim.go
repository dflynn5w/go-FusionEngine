package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	fmt.Println("The Default ip address is 127.0.0.1, to change pass the flag '-ip' with the ip desired to be used ")

	var ip string
	flag.StringVar(&ip, "ip", "127.0.0.1", "IP on the simulator will Listen")
	flag.Parse()

	commandAddr := ip + ":23"
	cmd, err := net.Listen("tcp", commandAddr)
	if err != nil {
		fmt.Println("unable to create command port listener")
	}
	fmt.Println("listening for connection on command port at", commandAddr)
	commandPort, err := cmd.Accept()
	if err != nil {
		fmt.Println("unable to accept the command port connection")
	}
	fmt.Println("connection accepted")
	v := "OK!"
	w := []byte(v)
	commandPort.Write(w)
	trackPort(ip)

	commandPort.Close()
}

func trackPort(ip string) {
	addr := ip + ":29982"
	conn, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Println("Failed to establish listener for track port")
	}
	fmt.Println("listening for connection on track port at", ip)
	fmt.Printf("server: %s", addr)

	outputConn, err := conn.Accept()
	fmt.Println("connection accepted")
	if err != nil {
		fmt.Println("error accepting connection!!")
	}
	for i := 1; i <= 10000; i++ {

		filename := fmt.Sprintf("track_data/track_%d.bin", i)

		track, err := readBinaryTrackFile(filename)
		if err != nil {
			fmt.Println("unable to read file")
		}
		outputConn.Write(track)
		i++
		fmt.Printf("tracks sent %d", i)
		time.Sleep(time.Second)

	}
}

/////TODO finish status port simulator
// func statusPort(ip string)	{
// 	statAddr := ip + ":29979"
// 	statPortSim, err := net.Listen("tcp", statAddr)
// 		if err != nil{
// 			fmt.Println("Unable to create status Port listener")
// 		}
// 	statusConn, err := conn.Accept()
// 	if err != nil {
// 		fmt.Println("unable to create connection on Status Port")
// 	}
// 	for {
// 		status.Write("<syststatus> 356 uint32 in bytes, 16empty bytes, uint32 of 5 in bytes, 308 bytes of whatever")
// 	}

// }

// readBinaryTrackFile reads the file at the provided location, and returns the contents as a []byte

func readBinaryTrackFile(filename string) ([]byte, error) {
	file, err := os.Open(filename)

	if err != nil {
		return nil, err
	}
	defer file.Close()

	stats, statsErr := file.Stat()
	if statsErr != nil {
		return nil, statsErr
	}

	size := stats.Size()
	bytes := make([]byte, size)

	bufr := bufio.NewReader(file)
	_, err = bufr.Read(bytes)

	return bytes, err
}
