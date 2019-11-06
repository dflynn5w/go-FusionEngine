This is directions to run the Detect server simulator.
The executable should be Named "DetectServerSimulator.exe"
To start this program with other than the default IP address of "127.0.0.1:12345" you will need to start the program in the command line as such:

DetectServerSimulator.exe -ServerIP "<New IP Address>" -ServerPort "<New Port Number>"

Upon starting the program waits for a connection from a client, Once a TCP cconnection has been established Heartbeats will be sent 2 per second until the connection has been disconnected.  The Time tags on the Json structures sent are current, "starttime" fields are 10 minutes prior to the current time.  It should be noted that the Server can send these messages to multiple clients simultaneously if desired.  

To send Drone Detections Press the following keys to send a detection JSON Message:

F1-LightBridge DJI detection
F2-Phantom 3 Wifi detection 
F3-Mavic Wifi detection
F4-Yuneec Wifi detection
F5-Unrecognized Wifi drone detection
 
