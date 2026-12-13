package collector

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

func useFakeListenerScan(t *testing.T, fn func() listenerScan) {
	t.Helper()
	old := scanListenersFn
	scanListenersFn = fn
	resetListenerScanCache()
	t.Cleanup(func() {
		scanListenersFn = old
		resetListenerScanCache()
	})
}

func resetListenerScanCache() {
	listeners.mu.Lock()
	listeners.scan = listenerScan{}
	listeners.expires = time.Time{}
	listeners.mu.Unlock()
}

func TestParseLsofListeners(t *testing.T) {
	output := `COMMAND    PID   USER   FD   TYPE DEVICE SIZE/OFF NODE NAME
harnessd   123 ubuntu  6u  IPv4 12345      0t0  TCP 127.0.0.1:9191 (LISTEN)
ssh       456 ubuntu  3u  IPv6 23456      0t0  TCP *:22 (LISTEN)
ssh       456 ubuntu  4u  IPv4 23457      0t0  TCP *:22 (LISTEN)
`
	scan := parseLsofListeners(output)
	if !scan.listening[9191] || !scan.listening[22] {
		t.Fatalf("listening map missing expected ports: %+v", scan.listening)
	}
	if len(scan.ports) != 2 {
		t.Fatalf("len(ports) = %d, want 2: %+v", len(scan.ports), scan.ports)
	}
	if scan.ports[0].Port != "22" || scan.ports[0].Service != "SSH" {
		t.Errorf("first port = %+v, want sorted SSH port 22", scan.ports[0])
	}
	if scan.ports[1].Port != "9191" || scan.ports[1].Service != "Dashboard" {
		t.Errorf("second port = %+v, want Dashboard port 9191", scan.ports[1])
	}
}

func TestServicesAndPortsShareListenerScan(t *testing.T) {
	var calls atomic.Int32
	useFakeListenerScan(t, func() listenerScan {
		calls.Add(1)
		return listenerScan{
			ports: []model.Port{{Port: "22", Process: "ssh", Service: "SSH"}},
			listening: map[int]bool{
				22: true,
			},
		}
	})

	services := GetServices()
	ports := GetPorts()
	if got := calls.Load(); got != 1 {
		t.Fatalf("scan calls = %d, want 1", got)
	}
	if len(ports) != 1 || ports[0].Port != "22" {
		t.Fatalf("ports = %+v, want port 22", ports)
	}

	sshUp := false
	for _, service := range services {
		if service.Name == "SSH" && service.Status == "UP" {
			sshUp = true
		}
	}
	if !sshUp {
		t.Errorf("SSH status not UP in %+v", services)
	}
}

func TestListenerScanCoalescesConcurrentCallers(t *testing.T) {
	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	useFakeListenerScan(t, func() listenerScan {
		calls.Add(1)
		once.Do(func() { close(started) })
		<-release
		return listenerScan{listening: map[int]bool{22: true}}
	})

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = getListenerScan()
		}()
	}
	<-started
	close(release)
	wg.Wait()

	if got := calls.Load(); got != 1 {
		t.Fatalf("scan calls = %d, want 1", got)
	}

	listeners.mu.Lock()
	listeners.expires = time.Now().Add(-time.Second)
	listeners.mu.Unlock()
	_ = getListenerScan()
	if got := calls.Load(); got != 2 {
		t.Fatalf("scan calls after expiry = %d, want 2", got)
	}
}

func TestListenerScanResultsAreIsolatedFromCallers(t *testing.T) {
	useFakeListenerScan(t, func() listenerScan {
		return listenerScan{
			ports:     []model.Port{{Port: "22", Process: "ssh", Service: "SSH"}},
			listening: map[int]bool{22: true},
		}
	})

	ports := GetPorts()
	if len(ports) != 1 {
		t.Fatalf("len(ports) = %d, want 1", len(ports))
	}
	ports[0].Port = "9999"

	fresh := GetPorts()
	if len(fresh) != 1 || fresh[0].Port != "22" {
		t.Fatalf("cached port mutated: %+v", fresh)
	}
}

func TestScanListenersLsofBoundsHangingScanner(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lsof")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nsleep 10\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	start := time.Now()
	scan := scanListenersLsof()
	elapsed := time.Since(start)
	if len(scan.ports) != 0 || len(scan.listening) != 0 {
		t.Fatalf("hanging scanner produced scan %+v, want empty", scan)
	}
	if elapsed > 4*time.Second {
		t.Fatalf("hanging lsof scan took %s, want bounded near 3s", elapsed)
	}
}
