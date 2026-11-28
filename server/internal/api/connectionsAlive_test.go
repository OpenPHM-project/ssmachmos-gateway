package api

import (
	"net"
	"testing"
	"time"
)

// Start each test with an empty list, and put back the old list afterwards.
func resetConnectionsAlive(t *testing.T) {
	t.Helper()
	connectionsMutex.Lock()
	old := connectionsAlive
	connectionsAlive = nil
	connectionsMutex.Unlock()

	t.Cleanup(func() {
		connectionsMutex.Lock()
		connectionsAlive = old
		connectionsMutex.Unlock()
	})
}

func aliveCount() int {
	connectionsMutex.Lock()
	defer connectionsMutex.Unlock()
	return len(connectionsAlive)
}

// Add two connections, remove one: one is left, and it is the right one.
func TestRemoveConnection_LeavesTheOtherOne(t *testing.T) {
	resetConnectionsAlive(t)

	var first, second net.Conn // the values are not used, only their addresses
	addConnection(&first)
	addConnection(&second)
	if got := aliveCount(); got != 2 {
		t.Fatalf("after adding two connections the list has %d, want 2", got)
	}

	removeConnection(&first)

	connectionsMutex.Lock()
	defer connectionsMutex.Unlock()
	if len(connectionsAlive) != 1 {
		t.Fatalf("after removing one the list has %d, want 1", len(connectionsAlive))
	}
	if connectionsAlive[0] != &second {
		t.Error("the wrong connection was removed: the remaining one is not the second")
	}
}

// Removing a connection that is not in the list must not panic or change the list.
func TestRemoveConnection_UnknownConnectionIsIgnored(t *testing.T) {
	resetConnectionsAlive(t)

	var inList, stranger net.Conn
	addConnection(&inList)

	removeConnection(&stranger)

	if got := aliveCount(); got != 1 {
		t.Errorf("the list has %d after removing an unknown connection, want 1", got)
	}
}

// The real path: handleConnection adds the connection, and removes it when the
// other side closes. Before the fix, the list never shrank.
func TestHandleConnection_RemovesConnectionWhenClosed(t *testing.T) {
	resetConnectionsAlive(t)

	waitForCount := func(want int, when string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for aliveCount() != want {
			if time.Now().After(deadline) {
				t.Fatalf("%s: the list has %d connections, want %d", when, aliveCount(), want)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}

	serverSide1, client1 := net.Pipe()
	serverSide2, client2 := net.Pipe()
	defer client1.Close()
	defer client2.Close()

	go handleConnection(&serverSide1)
	waitForCount(1, "after the first connection opened")
	go handleConnection(&serverSide2)
	waitForCount(2, "after the second connection opened")

	client1.Close() // only the first app disconnects
	waitForCount(1, "after the first connection closed")

	connectionsMutex.Lock()
	remaining := connectionsAlive[0]
	connectionsMutex.Unlock()
	if remaining != &serverSide2 {
		t.Error("the connection that is still open was removed instead of the closed one")
	}

	client2.Close()
	waitForCount(0, "after both connections closed")
}