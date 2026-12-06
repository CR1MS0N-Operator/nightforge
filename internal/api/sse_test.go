package api

import (
	"sync/atomic"
	"testing"
	"time"
)

func newTestHub(interval time.Duration, snapshotFn func() []byte) *Hub {
	return &Hub{
		clients:      make(map[chan []byte]struct{}),
		register:     make(chan chan []byte),
		unregister:   make(chan chan []byte),
		pollInterval: interval,
		snapshotFn:   snapshotFn,
	}
}

func waitForSnapshotCalls(t *testing.T, calls *atomic.Int32, want int32) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if calls.Load() >= want {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("snapshot calls = %d, want at least %d", calls.Load(), want)
}

func receivePayload(t *testing.T, ch <-chan []byte) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for SSE payload")
	}
}

func TestHubCollectsOnlyWhileClientsConnected(t *testing.T) {
	var calls atomic.Int32
	interval := 20 * time.Millisecond
	h := newTestHub(interval, func() []byte {
		calls.Add(1)
		return []byte(`{"ok":true}`)
	})
	go h.run()

	// An idle hub neither collects an eager startup snapshot nor collects on ticks.
	time.Sleep(2 * interval)
	if got := calls.Load(); got != 0 {
		t.Fatalf("idle snapshot calls = %d, want 0", got)
	}

	first := make(chan []byte, 4)
	h.register <- first
	receivePayload(t, first)
	if got := calls.Load(); got != 1 {
		t.Fatalf("snapshot calls after first registration = %d, want 1", got)
	}

	// Active clients still receive periodic snapshots.
	waitForSnapshotCalls(t, &calls, 2)

	// A second client joining an active stream reuses the latest snapshot.
	beforeSecond := calls.Load()
	second := make(chan []byte, 4)
	h.register <- second
	receivePayload(t, second)
	if got := calls.Load(); got != beforeSecond {
		t.Fatalf("snapshot calls after second registration = %d, want %d", got, beforeSecond)
	}

	h.unregister <- first
	h.unregister <- second

	// Once idle, collection stops. Allow any already-selected tick to settle first.
	time.Sleep(2 * interval)
	stable := calls.Load()
	time.Sleep(3 * interval)
	if got := calls.Load(); got != stable {
		t.Fatalf("idle hub kept collecting: calls moved from %d to %d", stable, got)
	}

	// A client joining after an idle period gets a fresh snapshot, not a stale one.
	third := make(chan []byte, 4)
	h.register <- third
	receivePayload(t, third)
	if got := calls.Load(); got != stable+1 {
		t.Fatalf("snapshot calls after idle registration = %d, want %d", got, stable+1)
	}
}

func BenchmarkSnapshot(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = snapshot()
	}
}
