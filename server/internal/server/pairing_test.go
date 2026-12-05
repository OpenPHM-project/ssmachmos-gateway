package server

import (
	"testing"

	"github.com/jukuly/ss_machmos/server/internal/model"
)

// TestSensorExistsMatchesWholeMac checks that two sensors whose MACs share
// the first byte are told apart, and an unknown MAC returns nil.
func TestSensorExistsMatchesWholeMac(t *testing.T) {
	old := model.Sensors
	t.Cleanup(func() { model.Sensors = old })

	model.Sensors = []model.Sensor{
		{Name: "first", Mac: [6]byte{1, 1, 1, 1, 1, 1}},
		{Name: "second", Mac: [6]byte{1, 2, 2, 2, 2, 2}},
	}

	found := sensorExists([6]byte{1, 2, 2, 2, 2, 2})
	if found == nil || found.Name != "second" {
		t.Error("expected to find the second sensor")
	}

	if sensorExists([6]byte{9, 9, 9, 9, 9, 9}) != nil {
		t.Error("expected nil for an unknown MAC")
	}
}
