package api

import (
	"strings"
	"testing"

	"github.com/jukuly/ss_machmos/server/internal/model"
	"github.com/jukuly/ss_machmos/server/internal/server"
)

// PAIR-ACCEPT and FORGET must answer "ERR:<COMMAND>:<reason>" when nothing
// happened. Before, they answered OK for a bad or unknown sensor.

// Put the sensor list back after a test.
func useSensors(t *testing.T, sensors []model.Sensor) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // sensors.json is written here, not to the real config
	old := model.Sensors
	model.Sensors = sensors
	t.Cleanup(func() { model.Sensors = old })
}

// --- PAIR-ACCEPT ---

func TestPairAccept_BadMacReturnsError(t *testing.T) {
	got := handleCommand("PAIR-ACCEPT not-a-mac", nil)

	if got != "ERR:PAIR-ACCEPT:invalid MAC address not-a-mac" {
		t.Errorf("reply = %q, want %q", got, "ERR:PAIR-ACCEPT:invalid MAC address not-a-mac")
	}
}

func TestPairAccept_PairingOffReturnsError(t *testing.T) {
	server.DisablePairing()

	got := handleCommand("PAIR-ACCEPT AA:BB:CC:DD:EE:FF", nil)

	if got != "ERR:PAIR-ACCEPT:pairing is not enabled" {
		t.Errorf("reply = %q, want %q", got, "ERR:PAIR-ACCEPT:pairing is not enabled")
	}
}

func TestPairAccept_SensorNotWaitingReturnsError(t *testing.T) {
	server.EnablePairing()
	t.Cleanup(server.DisablePairing)

	got := handleCommand("PAIR-ACCEPT AA:BB:CC:DD:EE:FF", nil)

	const want = "ERR:PAIR-ACCEPT:no sensor with MAC address AA:BB:CC:DD:EE:FF is waiting to pair"
	if got != want {
		t.Errorf("reply = %q, want %q", got, want)
	}
}

// --- FORGET ---

func TestForget_UnknownMacReturnsError(t *testing.T) {
	useSensors(t, []model.Sensor{{Mac: [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x01}}})

	got := handleCommand("FORGET AA:BB:CC:DD:EE:FF", nil)

	const want = "ERR:FORGET:Sensor with MAC address AA:BB:CC:DD:EE:FF not found"
	if got != want {
		t.Errorf("reply = %q, want %q", got, want)
	}
	if len(model.Sensors) != 1 {
		t.Errorf("the sensor list has %d sensors after forgetting an unknown one, want 1", len(model.Sensors))
	}
}

func TestForget_BadMacReturnsError(t *testing.T) {
	useSensors(t, []model.Sensor{})

	got := handleCommand("FORGET not-a-mac", nil)

	if got != "ERR:FORGET:invalid MAC address not-a-mac" {
		t.Errorf("reply = %q, want %q", got, "ERR:FORGET:invalid MAC address not-a-mac")
	}
}

// A real sensor must still be forgotten: the check must not block the normal case.
func TestForget_KnownSensorIsRemoved(t *testing.T) {
	keep := model.Sensor{Mac: [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x01}}
	gone := model.Sensor{Mac: [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x02}}
	useSensors(t, []model.Sensor{keep, gone})

	got := handleCommand("FORGET AA:BB:CC:DD:EE:02", nil)

	if !strings.HasPrefix(got, "OK:FORGET:") {
		t.Fatalf("reply = %q, want it to start with OK:FORGET:", got)
	}
	if len(model.Sensors) != 1 || model.Sensors[0].Mac != keep.Mac {
		t.Errorf("sensors after FORGET = %+v, want only the sensor ending in 01", model.Sensors)
	}
}