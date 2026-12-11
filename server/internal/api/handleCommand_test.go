package api

import (
	"strings"
	"testing"

	"github.com/jukuly/ss_machmos/server/internal/model"
	"github.com/jukuly/ss_machmos/server/internal/server"
)

// TestGetGatewayHidesPassword checks that GET-GATEWAY never sends the password.
func TestGetGatewayHidesPassword(t *testing.T) {
	old := server.Gateway
	t.Cleanup(func() { server.Gateway = old })
	server.Gateway = &model.Gateway{Id: "gw1", Password: "secret123"}

	res, err := getGateway()
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(res, "secret123") {
		t.Error("GET-GATEWAY reply contains the password")
	}
}
