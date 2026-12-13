package config

import "testing"

func TestIsLoopbackListenAddr(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:9191", "localhost:9191", "[::1]:9191"} {
		if !IsLoopbackListenAddr(addr) {
			t.Errorf("%s should be loopback", addr)
		}
	}
	for _, addr := range []string{":9191", "0.0.0.0:9191", "[::]:9191", "192.0.2.10:9191", "example.com:9191", "127.0.0.1"} {
		if IsLoopbackListenAddr(addr) {
			t.Errorf("%s should not be accepted as loopback-only", addr)
		}
	}
}
