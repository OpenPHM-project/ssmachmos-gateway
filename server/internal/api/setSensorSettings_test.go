package api

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jukuly/ss_machmos/server/internal/model"
)

// A failed batch update must leave all sensor settings unchanged,
// both in memory and on disk.
func TestSetSensorSettings_AllOrNothing(t *testing.T) {
	tests := []struct {
		name    string
		updates string
		wantErr string
	}{
		{
			"valid name followed by invalid boolean",
			"name Pump device_active maybe",
			"device_active",
		},
		{
			"valid frequency followed by invalid duration",
			"vibration_sampling_frequency 4000 vibration_sampling_duration -1",
			"sampling_duration",
		},
		{
			"invalid setting followed by valid name",
			"device_active maybe name Pump",
			"device_active",
		},
		{
			"incomplete setting pair",
			"name Pump device_active",
			"incomplete setting pair",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useSensorsFile(t, nil)

			mac := [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
			model.Sensors = []model.Sensor{}

			if err := model.AddSensor(mac, []string{"vibration", "temperature"}, 100000); err != nil {
				t.Fatal(err)
			}

			// Capture the original in-memory configuration.
			before, err := json.Marshal(model.Sensors)
			if err != nil {
				t.Fatal(err)
			}

			// Capture the original saved configuration.
			dir, err := model.GetConfigDir()
			if err != nil {
				t.Fatal(err)
			}

			filePath := filepath.Join(dir, model.SENSORS_FILE)

			beforeDisk, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatal(err)
			}

			// Send the batch update through the API.
			command := "SET-SENSOR-SETTINGS " +
				model.MacToString(mac) + " " + tt.updates

			got := handleCommand(command, nil)

			// Verify the error response.
			if !strings.HasPrefix(got, "ERR:SET-SENSOR-SETTINGS:") {
				t.Fatalf("unexpected reply: %q", got)
			}

			if !strings.Contains(got, tt.wantErr) {
				t.Errorf("reply = %q, want it to mention %q", got, tt.wantErr)
			}

			// Verify that the in-memory sensor was not changed.
			after, err := json.Marshal(model.Sensors)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(before, after) {
				t.Errorf("sensor changed after failed update:\nbefore: %s\nafter: %s", before, after)
			}

			// Verify that the saved configuration was not changed.
			afterDisk, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(beforeDisk, afterDisk) {
				t.Error("sensors.json changed after failed update")
			}
		})
	}
}
