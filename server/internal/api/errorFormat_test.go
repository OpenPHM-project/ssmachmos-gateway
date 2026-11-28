package api

import (
	"strings"
	"testing"
)

// The app reads every error reply as "ERR:<COMMAND>:<reason>", so the command
// name in the reply must be exactly the command that was sent.

// VIEW with no MAC address must answer "ERR:VIEW:...", not a bare "ERR:...".
func TestHandleCommand_ViewWithoutArgumentReplyFormat(t *testing.T) {
	got := handleCommand("VIEW", nil)

	if got != "ERR:VIEW:not enough arguments" {
		t.Errorf("reply = %q, want %q", got, "ERR:VIEW:not enough arguments")
	}
}

// SET-GATEWAY-PASSWORD with no password must name its command in the reply.
func TestHandleCommand_SetGatewayPasswordWithoutArgumentReplyFormat(t *testing.T) {
	got := handleCommand("SET-GATEWAY-PASSWORD", nil)

	if got != "ERR:SET-GATEWAY-PASSWORD:not enough arguments" {
		t.Errorf("reply = %q, want %q", got, "ERR:SET-GATEWAY-PASSWORD:not enough arguments")
	}
}

// SET-SENSOR-SETTINGS with an invalid MAC must reply "ERR:SET-SENSOR-SETTINGS:"
// (with the final S). The reason after the second colon comes from the MAC
// parser, so only the prefix is checked, and it must have a reason.
func TestHandleCommand_SetSensorSettingsBadMacReplyFormat(t *testing.T) {
	got := handleCommand("SET-SENSOR-SETTINGS not-a-mac sampling_frequency 100", nil)

	const prefix = "ERR:SET-SENSOR-SETTINGS:"
	if !strings.HasPrefix(got, prefix) {
		t.Fatalf("reply = %q, want it to start with %q", got, prefix)
	}
	if reason := strings.TrimPrefix(got, prefix); reason == "" {
		t.Errorf("reply = %q, want a reason after %q", got, prefix)
	}
}