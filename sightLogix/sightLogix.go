package sightLogix

import (
    "fmt"
    "net"
)

func sightLogixListen(sourceName string, sourceIP string, sourcePort string, alarmID int, outputs []strings, AlarmDestName []string, AlarmChan []chan tracks.Alarm , &wg *sync.WaitGroup){
    addr := sourceIP + sourcePort

    listener, err := net.Listen("tcp", outputAddr)
	if err != nil {
		log.WithError(err).WithField("outputAddress", outputAddr).Fatal("unable to create listener at output address")
	}
	defer outputListener.Close()

	connections := make(chan net.Conn)

	// this function runs in a separate goroutine, so that we are always listening for Command Bridge to connect
	go acceptConnection(outputListener, connections)

	for{
		newConn := <-outputConnections
		log.Info("new output connection opened")
		newConn.Close()

		a := tracks.Alarm{
			SourceName: sourceName,
			AlarmID: alarmID,
		}

		for i, _ := range outputs{
			
			outputs[i].Channel <- a
		} 
// TODO figure out where the wait group should be returned/how it should be returned
	}


}
func acceptConnection(listener net.Listener, connections chan net.Conn) {
	for {
		conn, err := listener.Accept()
		if err == nil {
			connections <- conn
		}
	}
}
