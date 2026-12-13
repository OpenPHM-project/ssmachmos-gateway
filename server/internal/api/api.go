// Package api lets the CLI and the GUI control the gateway.
// It listens on a Unix socket (/run/ss_machmos.sock), runs each command, and sends back the answer.
package api

import (
	"bufio"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/jukuly/ss_machmos/server/internal/model"
	"github.com/jukuly/ss_machmos/server/internal/out"
	"github.com/jukuly/ss_machmos/server/internal/server"
)

// connectionsAlive lists every CLI/GUI currently connected.
// OUT OF DATE: only the old Broadcast below used this; out.Broadcast replaced it.
// Every connection runs in its own goroutine, so use connectionsMutex when changing it.
var connectionsAlive []*net.Conn
var connectionsMutex sync.Mutex

// addConnection puts a new connection in connectionsAlive.
func addConnection(conn *net.Conn) {
	connectionsMutex.Lock()
	defer connectionsMutex.Unlock()
	connectionsAlive = append(connectionsAlive, conn)
}

// removeConnection takes a closed connection out of connectionsAlive.
// It does nothing if the connection is not in the list.
func removeConnection(conn *net.Conn) {
	connectionsMutex.Lock()
	defer connectionsMutex.Unlock()
	i := slices.Index(connectionsAlive, conn)
	if i == -1 {
		return
	}
	connectionsAlive = slices.Delete(connectionsAlive, i, i+1)
}

// shouldExit tells Start to stop accepting connections.
// OUT OF DATE: STOP exits the program right away, so this is never checked in time.
var shouldExit bool = false

// handleCommand runs one command (like "LIST" or "PAIR-ACCEPT <mac>") and returns the reply.
// Replies look like "OK:<COMMAND>:<result>" or "ERR:<COMMAND>:<reason>".
func handleCommand(command string, conn *net.Conn) string {
	parts := strings.Split(command, " ")

	if len(parts) == 0 {
		return "ERR:empty command"
	}
	switch parts[0] {
	case "PING":
		return "OK:PING:PONG"
	case "PID":
		return "OK:PID:" + strconv.Itoa(os.Getpid())
	case "LIST":
		// List devices paired
		res, err := list()
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:LIST:" + err.Error()
		}
		return "OK:LIST:" + res
	case "LIST-CONNECTED":
		// List device connection status
		res, err := listConnected()
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:LIST-CONNECTED:" + err.Error()
		}
		return "OK:LIST-CONNECTED:" + res
	case "COLLECT":
		if len(parts) < 2 {
			return "ERR:COLLECT:Not enough arguments, missing mac address"
		}
		err := deviceCollect(parts[1])
		if err != nil {
			out.Logger.Println("Error: ", err)
			return "ERR:COLLECT:" + err.Error()
		}
		return "OK:COLLECT:"
	case "LIST-PENDING-UPLOADS":
		res, err := pendingUploads()
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:LIST-PENDING-UPLOADS:" + err.Error()
		}
		return "OK:LIST-PENDING-UPLOADS:" + res
	case "VIEW":
		if len(parts) < 2 {
			return "ERR:VIEW:not enough arguments"
		}
		res, err := view(parts[1])
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:VIEW:" + err.Error()
		}
		return "OK:VIEW:" + res
	case "PAIR-LIST":
		res, err := pairListPending()
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:PAIR-LIST:" + err.Error()
		}
		return "OK:PAIR-LIST:" + res
	case "PAIR-ENABLE":
		// Save this connection as someone interested in pairing info
		out.PairingLock.Lock()
		out.PairingConnections[conn] = true
		out.PairingLock.Unlock()
		pairEnable()
		return "OK:PAIR-ENABLE:"
	case "PAIR-DISABLE":
		out.PairingLock.Lock()
		// Remove connection from update list
		delete(out.PairingConnections, conn)
		remaining := len(out.PairingConnections)
		out.PairingLock.Unlock()
		// Only turn pairing off when no one else is still waiting to pair.
		if remaining == 0 {
			pairDisable()
		}
		return "OK:PAIR-DISABLE:"
	case "PAIR-ACCEPT":
		if len(parts) < 2 {
			return "ERR:PAIR-ACCEPT:not enough arguments"
		}
		err := pairAccept(parts[1])
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:PAIR-ACCEPT:" + err.Error()
		}
		return "OK:PAIR-ACCEPT:"
	case "FORGET":
		if len(parts) < 2 {
			return "ERR:FORGET:not enough arguments"
		}
		err := forget(parts[1])
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:FORGET:" + err.Error()
		}
		return "OK:FORGET:"
	case "GET-GATEWAY":
		res, err := getGateway()
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:GET-GATEWAY:" + err.Error()
		}
		return "OK:GET-GATEWAY:" + res
	case "SET-GATEWAY-HTTP-ENDPOINT":
		if len(parts) < 2 {
			return "ERR:SET-GATEWAY-HTTP-ENDPOINT:not enough arguments"
		}
		var err error
		// "default" means the OpenPHM address.
		if parts[1] == "default" {
			err = model.SetGatewayHTTPEndpoint(server.Gateway, server.DEFAULT_GATEWAY_HTTP_ENDPOINT)
		} else {
			err = model.SetGatewayHTTPEndpoint(server.Gateway, parts[1])
		}
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:SET-GATEWAY-HTTP-ENDPOINT:" + err.Error()
		}
		return "OK:SET-GATEWAY-HTTP-ENDPOINT:"
	case "SET-GATEWAY-ID":
		if len(parts) < 2 {
			return "ERR:SET-GATEWAY-ID:not enough arguments"
		}
		// Rejoin the parts so an id can contain spaces.
		err := model.SetGatewayId(server.Gateway, strings.Join(parts[1:], " "))
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:SET-GATEWAY-ID:" + err.Error()
		}
		return "OK:SET-GATEWAY-ID:"
	case "SET-GATEWAY-PASSWORD":
		if len(parts) < 2 {
			return "ERR:SET-GATEWAY-PASSWORD:not enough arguments"
		}
		// Rejoin the parts so a password can contain spaces.
		err := model.SetGatewayPassword(server.Gateway, strings.Join(parts[1:], " "))
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:SET-GATEWAY-PASSWORD:" + err.Error()
		}
		return "OK:SET-GATEWAY-PASSWORD:"
	case "TEST-GATEWAY":
		err := model.TestGateway(server.Gateway)
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:TEST-GATEWAY:" + err.Error()
		}
		return "OK:TEST-GATEWAY"
	case "RELOAD-SENSOR-SETTINGS":
		err := model.LoadSensors()
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:RELOAD-SENSOR-SETTINGS:" + err.Error()
		}
		return "OK:RELOAD-SENSOR-SETTINGS:"
	case "SET-SENSOR-SETTINGS":
		if len(parts) < 2 {
			return "ERR:SET-SENSOR-SETTINGS:not enough arguments"
		}

		mac, err := model.StringToMac(parts[1])
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:SET-SENSOR-SETTINGS:" + err.Error()
		}

		// Settings come as pairs after the MAC: "<name> <value> <name> <value> ..."
		if (len(parts)-2)%2 != 0 {
			return "ERR:SET-SENSOR-SETTINGS:incomplete setting pair"
		}

		nbrOfSettings := (len(parts) - 2) / 2
		updates := make([]model.SensorSettingUpdate, 0, nbrOfSettings)

		for i := 0; i < nbrOfSettings; i++ {
			// FIXME: Replace this with JSON instead
			updates = append(updates, model.SensorSettingUpdate{
				Name:  parts[2+i*2],
				Value: parts[3+i*2],
			})
		}

		// Apply all settings together or leave the sensor unchanged.
		err = model.UpdateSensorSettings(mac, updates)
		if err != nil {
			out.Logger.Println("Error:", err)
			return "ERR:SET-SENSOR-SETTINGS:" + err.Error()
		}

		// Tell connected sensors to fetch their new settings.
		server.TriggerSettingCollection()
		return "OK:SET-SENSOR-SETTINGS:"
	case "ADD-LOGGER":
		out.LoggingLock.Lock()
		out.LoggingConnections[conn] = true
		out.LoggingLock.Unlock()
		out.Logger.Println("Adding logger")
		return "OK:ADD-LOGGER:"
	case "REMOVE-LOGGER":
		out.LoggingLock.Lock()
		delete(out.LoggingConnections, conn)
		out.LoggingLock.Unlock()
		return "OK:REMOVE-LOGGER:"
	case "STOP":
		// BUG: stop() exits the program right away, so the CLI never gets a reply.
		stop()
		// then exit loop
		shouldExit = true
	default:
		return "ERR:invalid command " + command
	}
	return "ERR:unknown"
}

// handleConnection reads commands from one CLI/GUI connection and writes back each reply.
// Each command and reply ends with a zero byte (\x00).
func handleConnection(conn *net.Conn) {
	defer (*conn).Close()

	addConnection(conn)
	defer removeConnection(conn)

	reader := bufio.NewReader(*conn)
	for {
		str, err := reader.ReadString('\x00')
		if err != nil {
			return
		}
		cs := strings.Split(str, "\x00")
		for _, c := range cs {
			if c == "" {
				continue
			}
			response := handleCommand(c, conn)
			// Terminate with zero byte
			// For socat you need to insert the zero byte character to terminate
			// echo -e "PAIR-LIST\0"
			// or printf "PAIR-LIST\0"
			// or CTRL-V then CTRL-SHIFT-2 to insert ^@ and terminate command
			(*conn).Write([]byte(response + "\x00"))
		}
	}
}

// OUT OF DATE: replaced by out.Broadcast in out/out.go.
// Send a message to all alive connections
// func Broadcast(msg string) {
// 	for _, conn := range connectionsAlive {
// 		(*conn).Write([]byte(msg + "\x00"))
// 	}
// 	out.Logger.Println(msg)
// }

// Start opens the Unix socket and handles each new CLI/GUI connection in the background.
// It runs until the program stops.
// Commands are zero terminated. Unix sockets are bidirectional
// https://beej.us/guide/bgipc/html/index-wide.html#unixsock
// BUG: anyone allowed to open /run/ss_machmos.sock can control the gateway (no permission check).
func Start() error {
	socketPath := "/run/ss_machmos.sock"
	// Delete any socket file left over from a previous run, or Listen fails.
	if err := os.RemoveAll(socketPath); err != nil {
		out.Logger.Println("Error:", err)
		return err
	}

	// Setup receiver
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		out.Logger.Println("Error:", err)
		return err
	}
	defer listener.Close()

	for shouldExit == false {
		// Accept returns another socket descriptor
		conn, err := listener.Accept()
		if err != nil {
			out.Logger.Println("Error:", err)
			return err
		}
		go handleConnection(&conn)
	}

	return nil
}
