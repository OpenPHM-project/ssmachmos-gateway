package server

import (
	"strings"
	"testing"

	"github.com/jukuly/ss_machmos/server/internal/model"
)

// Pair() used to return nothing, so PAIR-ACCEPT could not tell the app when it failed.
// These tests check that it now returns an error when it fails and nil when it works.

// Use an empty pairing state and empty sensor list, and put the old ones back afterwards.
func usePairingState(t *testing.T, active bool) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // sensors.json is written here, not to the real config
	oldState, oldSensors := state, model.Sensors
	state = pairingState{active: active, requested: map[[6]byte]request{}}
	model.Sensors = []model.Sensor{}
	t.Cleanup(func() { state, model.Sensors = oldState, oldSensors })
}

func TestPair_PairingOffReturnsError(t *testing.T) {
	usePairingState(t, false)
	mac := [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
	state.requested[mac] = request{announcedSensors: true} // waiting, but pairing is off

	err := Pair(mac)

	if err == nil || !strings.Contains(err.Error(), "not enabled") {
		t.Errorf("Pair with pairing off returned %v, want an error saying it is not enabled", err)
	}
	if len(model.Sensors) != 0 {
		t.Error("a sensor was added even though pairing is off")
	}
}

func TestPair_SensorNotWaitingReturnsError(t *testing.T) {
	usePairingState(t, true)

	err := Pair([6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF})

	if err == nil || !strings.Contains(err.Error(), "AA:BB:CC:DD:EE:FF") {
		t.Errorf("Pair for a sensor that is not waiting returned %v, want an error naming the address", err)
	}
	if len(model.Sensors) != 0 {
		t.Error("a sensor was added that was never waiting")
	}
}

func TestPair_WaitingSensorIsAdded(t *testing.T) {
	usePairingState(t, true)
	mac := [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x01}
	state.requested[mac] = request{
		announcedModel:     "machmo",
		dataTypes:          []string{"vibration"},
		collectionCapacity: 100000,
		announcedSensors:   true,
	}

	err := Pair(mac)

	if err != nil {
		t.Fatalf("Pair for a waiting sensor returned %v, want nil", err)
	}
	if len(model.Sensors) != 1 || model.Sensors[0].Mac != mac {
		t.Errorf("sensors after pairing = %+v, want the waiting sensor", model.Sensors)
	}
	if _, stillWaiting := state.requested[mac]; stillWaiting {
		t.Error("the sensor is still in the waiting list after it was paired")
	}
}