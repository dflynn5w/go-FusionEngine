# go-FusionEngine
This is meant to combine the earier versions of SRI STP and Go-GetEmTiger into one dynamicly deployable program. 
Included in this Git are the dependent packages for each of the nodes of the system, currently:
        Witness
        CommandBridge
        Echodyne Radar 
        TimeZero
        
To build Go-SRIFusionEngine only GO needs to be installed on the machine being used, build from the command line with <code>go build -o 'DesiredExicutableName.exe'</code>

Major TODOs are finsih the Echodyne radar controler which listens on the status port and restarts the radar if any error message is recieved.  NOTE all Echodyne testing was written based off of documentation provided by Echodyne and has yet to be tested on an actual unit.  The radar simulator was written to do exactly what I interpreted their documentation to mean. 
