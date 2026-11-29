package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jukuly/ss_machmos/server/internal/model"
)

// RELOAD-SENSOR-SETTINGS must say ERR: when sensors.json can't be loaded.
// Before, it ignored the error from LoadSensors() and always replied OK.

// Point the config folder at a temporary one holding this sensors.json text,
// and put the old sensor list back afterwards. A nil text means no file.
func useSensorsFile(t *testing.T, contents *string) {
	t.Helper()
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	if contents != nil {
		dir := filepath.Join(configHome, "ss_machmos")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, model.SENSORS_FILE), []byte(*contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := model.Sensors
	t.Cleanup(func() { model.Sensors = old })
}

func str(s string) *string { return &s }

func TestReloadSensorSettings_BrokenJSONReturnsError(t *testing.T) {
	useSensorsFile(t, str("{this is not json"))
	existing := []model.Sensor{{Name: "keep me"}}
	model.Sensors = existing

	got := handleCommand("RELOAD-SENSOR-SETTINGS", nil)

	const prefix = "ERR:RELOAD-SENSOR-SETTINGS:"
	if !strings.HasPrefix(got, prefix) {
		t.Fatalf("reply = %q, want it to start with %q", got, prefix)
	}
	if strings.TrimPrefix(got, prefix) == "" {
		t.Errorf("reply = %q, want a reason after %q", got, prefix)
	}
	if len(model.Sensors) != 1 || model.Sensors[0].Name != "keep me" {
		t.Errorf("the sensor list changed to %+v after a failed reload, want it left as it was", model.Sensors)
	}
}

// Valid JSON that holds an invalid sensor (no name) must also be an error.
func TestReloadSensorSettings_InvalidSensorReturnsError(t *testing.T) {
	useSensorsFile(t, str("[{}]"))

	got := handleCommand("RELOAD-SENSOR-SETTINGS", nil)

	if !strings.HasPrefix(got, "ERR:RELOAD-SENSOR-SETTINGS:") {
		t.Errorf("reply = %q, want it to start with ERR:RELOAD-SENSOR-SETTINGS:", got)
	}
}

// A good file must still reload and reply OK: the check must not block the normal case.
func TestReloadSensorSettings_ValidFileReloads(t *testing.T) {
	useSensorsFile(t, str(`[{"Name": "Sensor one"}]`))
	model.Sensors = nil

	got := handleCommand("RELOAD-SENSOR-SETTINGS", nil)

	if got != "OK:RELOAD-SENSOR-SETTINGS:" {
		t.Fatalf("reply = %q, want OK:RELOAD-SENSOR-SETTINGS:", got)
	}
	if len(model.Sensors) != 1 || model.Sensors[0].Name != "Sensor one" {
		t.Errorf("sensors after reload = %+v, want the one from the file", model.Sensors)
	}
}

// A missing file is normal (first run): LoadSensors gives an empty list, and that is OK.
func TestReloadSensorSettings_MissingFileIsOK(t *testing.T) {
	useSensorsFile(t, nil)

	got := handleCommand("RELOAD-SENSOR-SETTINGS", nil)

	if got != "OK:RELOAD-SENSOR-SETTINGS:" {
		t.Errorf("reply = %q, want OK:RELOAD-SENSOR-SETTINGS:", got)
	}
}