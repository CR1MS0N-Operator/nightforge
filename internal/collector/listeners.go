package collector

import (
	"context"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// listenerScanTTL bounds how long a listener scan can be reused. The SSE
// dashboard already refreshes every ten seconds, so two seconds keeps direct
// API answers fresh while coalescing each dashboard burst and SSE snapshot.
const listenerScanTTL = 2 * time.Second

type listenerScan struct {
	ports     []model.Port
	listening map[int]bool
}

type listenerScanCache struct {
	mu      sync.Mutex
	scan    listenerScan
	expires time.Time
}

var (
	listeners       listenerScanCache
	scanListenersFn = scanListenersLsof
)

// getListenerScan returns the current listener scan, coalescing concurrent
// callers and reusing a scan for listenerScanTTL. Errors produce an empty
// scan, matching the previous collectors' behavior when lsof failed.
func getListenerScan() listenerScan {
	listeners.mu.Lock()
	defer listeners.mu.Unlock()

	if time.Now().Before(listeners.expires) {
		return cloneListenerScan(listeners.scan)
	}

	scan := scanListenersFn()
	listeners.scan = scan
	listeners.expires = time.Now().Add(listenerScanTTL)
	return cloneListenerScan(scan)
}

func cloneListenerScan(scan listenerScan) listenerScan {
	out := listenerScan{
		ports:     append([]model.Port(nil), scan.ports...),
		listening: make(map[int]bool, len(scan.listening)),
	}
	for port, ok := range scan.listening {
		out.listening[port] = ok
	}
	return out
}

func scanListenersLsof() listenerScan {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "lsof", "-iTCP", "-sTCP:LISTEN", "-P", "-n")
	// lsof itself does not shell out, but scanners and wrappers can leave child
	// processes holding the output pipe. Run in a separate process group so a
	// timeout terminates the whole scan instead of waiting for grandchildren.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	out, err := cmd.Output()
	if err != nil {
		return listenerScan{listening: map[int]bool{}}
	}
	return parseLsofListeners(string(out))
}

func parseLsofListeners(output string) listenerScan {
	scan := listenerScan{listening: make(map[int]bool)}
	seen := make(map[int]bool)

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 10 {
			continue
		}

		// lsof output: COMMAND PID USER FD TYPE DEVICE SIZE/OFF NODE NAME (LISTEN)
		// NAME is second-to-last field: "127.0.0.1:8585" or "*:10250".
		cmdName := parts[0]
		addr := parts[len(parts)-2]
		colonIdx := strings.LastIndex(addr, ":")
		if colonIdx < 0 {
			continue
		}
		portStr := strings.TrimRight(addr[colonIdx+1:], "]")
		portNum, err := strconv.Atoi(portStr)
		if err != nil {
			continue
		}

		scan.listening[portNum] = true
		if seen[portNum] {
			continue
		}
		seen[portNum] = true

		service := cmdName
		if name, ok := PortServices[portNum]; ok {
			service = name
		}
		scan.ports = append(scan.ports, model.Port{
			Port:    portStr,
			Process: cmdName,
			Service: service,
		})
	}

	sort.Slice(scan.ports, func(i, j int) bool {
		pi, _ := strconv.Atoi(scan.ports[i].Port)
		pj, _ := strconv.Atoi(scan.ports[j].Port)
		return pi < pj
	})
	return scan
}
