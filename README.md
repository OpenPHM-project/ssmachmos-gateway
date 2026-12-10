# Sensor Suite Machine Monitoring System

The Sensor Suite Machine Monitoring System (SSMachMoS) is a system that manages
MachMoS devices. It consists of a background process that handles device
authentication and configuration, and a GUI to interface with the process.

# Setup

## What you need

- Linux with a Bluetooth adapter that supports BLE, and the Bluetooth service
  running (check with `systemctl status bluetooth`)
- [Go](https://go.dev/dl/) 1.22 or newer, to build the gateway
- [Flutter](https://docs.flutter.dev/get-started/install) 3.27 or newer with
  Linux desktop support, to run the app

## Build the gateway

From the root of the repository:

```sh
cd server
go build -o ssmachmos ./cmd/ssmachmos/ssmachmos.go
sudo mv ssmachmos /usr/local/bin/
```

Moving it to `/usr/local/bin` lets you run it as `ssmachmos` from anywhere.
Any other folder on your `PATH` works too.

## Start the gateway

```sh
ssmachmos serve
```

The gateway keeps running in the background, separate from the app and the
command line, so closing the app does not stop it. To stop it:

```sh
ssmachmos stop
```

You can also start and stop it from the app. To see every command, run
`ssmachmos help`.

## Run the app

```sh
cd gui/ss_machmos_gui
flutter pub get
flutter run -d linux
```

The app has four tabs: Sensors, Gateway, Logs and Help.

## Set the gateway ID, password and cloud address

With the gateway running, open the Gateway tab in the app and fill in:

- **Gateway ID** and **Gateway password**: the ones you chose when you created
  the gateway on [openphm.org](https://openphm.org).
- **HTTP Endpoint**: where the data is sent. It defaults to the openMachMoS
  cloud (`https://openphm.org/gateway_data`), and the restore button next to
  the field puts that default back.

Click **Save**. The gateway then tests the settings and shows a message if they
are not valid.

# Back-end

The back-end is a Linux process written in Go, and depends on a modified fork of
[[https://github.com/tinygo-org/bluetooth][go-bluetooth]]. The server acts as a
BLE GATT peripheral (server) and advertises to potential sensor devices. In this
configuration MachMoS devices scan for devices that advertise the control
service UUID and initiate pairing, as it is less power-intensive than
advertising. The back-end server advertises two services, one for control and
one for data upload. The control service provides a per-sensor configuration
characteristic and a time synchronization characteristic.

## Per-sensor configuration characteristic

The per-sensor configuration characteristic accepts writes from MachMoS devices
and (if not already paired) counts as the start of the pairing process. When a
device configuration is updated, a BLE notification request is sent out to all
devices connected. Devices then respond to the notification and read the
configuration characteristic. A device reading from the per-sensor configuration
characteristic will receive:

- Whether to start sampling, or stay connected on standby
- How long to sleep after each sample and upload cycle
- Sampling configuration for each sensor on-board
  - Should sensor chip be activated
  - Sampling frequency in Hz
  - Sampling duration in seconds
  
## Time synchronization characteristic

The time synchronization characteristic currently simply returns the time the
characteristic read request was received. Later it should involve an NTP-like
procedure for more accurate time measurement.

# Front-end

The front-end is a GUI written in Flutter. It exposes a structured and easy way
to modify the configuration files and a real-time status pane of all known
device. The GUI provides a way to handle device registration without manually
recording the MAC address of MachMoS devices.

# Helpful links for developers

- [[https://docs.arduino.cc/libraries/arduinoble/][Arduino description of a BLE network]]
- [[https://docs.flutter.dev/data-and-backend/state-mgmt/simple][Simple app state management with provider on Flutter]]
- 
